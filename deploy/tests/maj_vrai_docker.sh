#!/usr/bin/env bash
# Mise à jour de ForgeNet avec un vrai Docker (#210, ADR-0011).
#
# Installe ForgeNet avec install.sh, puis :
#   1. lance une mise à jour vers une image volontairement cassée : ForgeNet
#      doit revenir seul à la version d'avant ;
#   2. lance une mise à jour qui réussit ;
#   3. revient à la sauvegarde faite par cette mise à jour avec forgenet restore.
# À chaque étape : la version en service, la santé du serveur, les comptes en
# base, et une application déployée qui ne doit jamais être arrêtée.
#
# Les images sont construites depuis le dépôt et servies par un registre local ;
# un faux GitHub local sert les fiches de release. L'image d'essai remplace pour
# cela trois valeurs à la construction (EXTRA_LDFLAGS) ; une image publiée ne le
# fait pas.
#
# À lancer en root sur une machine jetable (la CI, une VM) : il prend les ports
# 80 et 443, écrit /opt/forgenet et /usr/local/bin/forgenet. Il refuse de tourner
# si une installation existe déjà, et retire à la fin tout ce qu'il a créé.
#   sudo FORGENET_E2E=1 bash deploy/tests/maj_vrai_docker.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
INSTALL_DIR=/opt/forgenet
REGISTRY_PORT=5000
IMAGE="localhost:$REGISTRY_PORT/forgenet-server"
FAKE_PORT=8765
# Versions d'essai : l'installée, la cassée (plus récente), la bonne (plus
# récente encore, puisqu'une mise à jour refuse de redescendre).
V_INSTALLED=0.98.0
V_BROKEN=0.98.5
V_GOOD=0.99.0
APP_PROJECT=forgenet-temoin

pass=0
fail=0
check() {
	local name="$1" got="$2" want="$3"
	if [ "$got" = "$want" ]; then
		pass=$((pass + 1))
		printf 'ok    %s\n' "$name"
	else
		fail=$((fail + 1))
		printf 'ÉCHEC %s\n      attendu : %s\n      obtenu  : %s\n' "$name" "$want" "$got"
	fi
}
step() { printf '\n==> %s\n' "$*"; }
die() {
	printf 'ERREUR : %s\n' "$*" >&2
	exit 2
}

[ "${FORGENET_E2E:-}" = 1 ] || die "test destructif : à lancer sur une machine jetable, avec FORGENET_E2E=1"
[ "$(id -u)" -eq 0 ] || die "à lancer en root"
for cmd in docker python3 curl; do
	command -v "$cmd" >/dev/null || die "$cmd introuvable"
done
[ ! -e "$INSTALL_DIR" ] || die "$INSTALL_DIR existe déjà : ce test ne touche pas à une vraie installation"
! docker container inspect forgenet-server >/dev/null 2>&1 || die "un conteneur forgenet-server existe déjà"

WORK="$(mktemp -d)"
FAKE_PID=""
cleanup() {
	set +e
	[ -n "$FAKE_PID" ] && kill "$FAKE_PID" 2>/dev/null
	if [ -f "$INSTALL_DIR/docker-compose.yml" ]; then
		docker compose --project-directory "$INSTALL_DIR" -f "$INSTALL_DIR/docker-compose.yml" down -v >/dev/null 2>&1
	fi
	docker rm -f forgenet-updater forgenet-e2e-registry >/dev/null 2>&1
	docker compose -p "$APP_PROJECT" -f "$WORK/temoin.yml" down >/dev/null 2>&1
	rm -rf "$INSTALL_DIR" /usr/local/bin/forgenet "$WORK"
}
trap cleanup EXIT

# Le conteneur de mise à jour joint le faux GitHub par la passerelle du réseau
# bridge, l'adresse de l'hôte vue des conteneurs.
GATEWAY="$(docker network inspect bridge -f '{{(index .IPAM.Config 0).Gateway}}')"
FAKE="http://$GATEWAY:$FAKE_PORT"

step "Registre local et images d'essai"
docker run -d --name forgenet-e2e-registry -p "127.0.0.1:$REGISTRY_PORT:5000" registry:2.8.3 >/dev/null
for _ in $(seq 1 30); do
	curl -fsS "http://127.0.0.1:$REGISTRY_PORT/v2/" >/dev/null 2>&1 && break
	sleep 1
done

pkg=github.com/forgelab-dev/lfa-forgenet/internal/update
ldflags="-X $pkg.OfficialImage=$IMAGE -X $pkg.defaultAPI=$FAKE -X $pkg.defaultRaw=$FAKE/raw"
declare -A DIGEST
push() {
	docker push -q "$IMAGE:$1" >/dev/null
	DIGEST[$1]="$(docker image inspect -f '{{index .RepoDigests 0}}' "$IMAGE:$1" | sed 's/.*@//')"
}
build() {
	docker build -q -f "$ROOT/deploy/Dockerfile" --build-arg VERSION="$1" --build-arg EXTRA_LDFLAGS="$ldflags" \
		-t "$IMAGE:$1" "$ROOT" >/dev/null
	push "$1"
}
build "$V_INSTALLED"
build "$V_GOOD"
# La version cassée : le serveur s'arrête aussitôt lancé.
printf 'FROM %s:%s\nENTRYPOINT ["sh", "-c", "echo version cassée exprès >&2; exit 1"]\n' "$IMAGE" "$V_INSTALLED" |
	docker build -q -t "$IMAGE:$V_BROKEN" - >/dev/null
push "$V_BROKEN"
printf 'images : %s\n' "${!DIGEST[*]}"

step "Fichiers d'installation et faux GitHub"
SOURCE="$WORK/source"
mkdir -p "$SOURCE"
sed "s|ghcr.io/forgelab-dev/forgenet-server|$IMAGE|" "$ROOT/deploy/docker-compose.yml" >"$SOURCE/docker-compose.yml"
cp "$ROOT/deploy/Caddyfile.base" "$ROOT/deploy/forgenet" "$ROOT/deploy/install.sh" "$SOURCE/"
grep -q "image: $IMAGE:" "$SOURCE/docker-compose.yml" || die "image du serveur introuvable dans docker-compose.yml"

GH="$WORK/github"
repo=forgelab-dev/lfa-forgenet
mkdir -p "$GH/repos/$repo"
compose_sum="$(sha256sum "$SOURCE/docker-compose.yml" | cut -d' ' -f1)"
caddy_sum="$(sha256sum "$SOURCE/Caddyfile.base" | cut -d' ' -f1)"
releases=""
for v in "$V_BROKEN" "$V_GOOD"; do
	mkdir -p "$GH/dl/$v" "$GH/raw/$repo/v$v/deploy"
	cp "$SOURCE/docker-compose.yml" "$SOURCE/Caddyfile.base" "$GH/raw/$repo/v$v/deploy/"
	printf '{"schema": 1, "version": "%s", "image": "%s", "digest": "%s", "notes_url": "https://exemple.org/v%s", "files": {"docker-compose.yml": "%s", "Caddyfile.base": "%s"}}\n' \
		"$v" "$IMAGE" "${DIGEST[$v]}" "$v" "$compose_sum" "$caddy_sum" >"$GH/dl/$v/forgenet-release.json"
	releases="$releases${releases:+,}{\"tag_name\": \"v$v\", \"draft\": false, \"assets\": [{\"name\": \"forgenet-release.json\", \"browser_download_url\": \"$FAKE/dl/$v/forgenet-release.json\"}]}"
done
printf '[%s]\n' "$releases" >"$GH/repos/$repo/releases"
python3 -m http.server "$FAKE_PORT" --bind "$GATEWAY" --directory "$GH" >"$WORK/github.log" 2>&1 &
FAKE_PID=$!
for _ in $(seq 1 30); do
	curl -fsS "$FAKE/repos/$repo/releases" >/dev/null 2>&1 && break
	sleep 1
done
curl -fsS "$FAKE/repos/$repo/releases" >/dev/null || die "faux GitHub injoignable sur $FAKE"

step "Installation de ForgeNet $V_INSTALLED"
bash "$SOURCE/install.sh" --source "$SOURCE" --version "$V_INSTALLED" \
	--admin-user e2eadmin --admin-email e2e@exemple.org --telemetry off </dev/null

# Un second compte, pour une base qui n'est pas vide.
printf 'mot-de-passe-du-membre\n' | docker exec -i forgenet-server forgenet-server user create \
	--username membre --email membre@exemple.org --role member >/dev/null

# accounts résume les comptes en base : une ligne par compte, empreinte du mot
# de passe comprise. La base est copiée hors du conteneur, avec son journal.
accounts() {
	local dir="$WORK/base"
	rm -rf "$dir"
	mkdir -p "$dir"
	local f
	for f in forgenet.db forgenet.db-wal forgenet.db-shm; do
		docker cp -q "forgenet-server:/var/lib/forgenet/$f" "$dir/$f" 2>/dev/null || true
	done
	python3 -I - "$dir/forgenet.db" <<'PY'
import hashlib, sqlite3, sys
rows = sqlite3.connect(sys.argv[1]).execute(
    "SELECT id, username, email, password_hash, role FROM users ORDER BY username").fetchall()
print(len(rows), hashlib.sha256(repr(rows).encode()).hexdigest()[:16])
PY
}
version() { docker exec forgenet-server forgenet-server -version | awk '{print $2}'; }
health() { docker inspect -f '{{.State.Health.Status}}' forgenet-server; }
app_started() { docker inspect -f '{{.State.StartedAt}}' "$APP_PROJECT-app-1"; }
wait_healthy() {
	local s=""
	for _ in $(seq 1 90); do
		s="$(health 2>/dev/null || true)"
		[ "$s" = healthy ] && return 0
		sleep 2
	done
	printf 'serveur pas sain : %s\n' "$s"
}

# Une application déployée à côté : une mise à jour ne doit jamais l'arrêter.
cat >"$WORK/temoin.yml" <<'YML'
services:
  app:
    image: busybox:1.37.0
    command: ["sleep", "86400"]
YML
docker compose -p "$APP_PROJECT" -f "$WORK/temoin.yml" up -d >/dev/null
APP_STARTED="$(app_started)"
ACCOUNTS="$(accounts)"
check "installation : version en service" "$(version)" "$V_INSTALLED"
check "installation : serveur sain" "$(health)" "healthy"
check "installation : deux comptes en base" "${ACCOUNTS%% *}" "2"

step "Mise à jour vers une version cassée ($V_BROKEN)"
broken=0
forgenet update --version "$V_BROKEN" >"$WORK/maj-cassee.log" 2>&1 || broken=$?
tail -n 5 "$WORK/maj-cassee.log"
wait_healthy
check "version cassée : la commande échoue" "$([ "$broken" -ne 0 ] && echo échec || echo réussite)" "échec"
check "version cassée : retour arrière annoncé" "$(grep -c "mise à jour annulée, retour à $V_INSTALLED" "$WORK/maj-cassee.log")" "1"
check "version cassée : ancienne version en service" "$(version)" "$V_INSTALLED"
check "version cassée : serveur sain" "$(health)" "healthy"
check "version cassée : comptes intacts" "$(accounts)" "$ACCOUNTS"
check "version cassée : .env revenu à l'ancienne version" "$(sed -n 's/^FORGENET_VERSION=//p' "$INSTALL_DIR/.env")" "$V_INSTALLED"
check "version cassée : application jamais arrêtée" "$(app_started)" "$APP_STARTED"

step "Mise à jour réussie ($V_GOOD)"
forgenet update --version "$V_GOOD" >"$WORK/maj-bonne.log" 2>&1 || true
tail -n 5 "$WORK/maj-bonne.log"
wait_healthy
check "bonne version : mise à jour terminée" "$(grep -c "mise à jour terminée" "$WORK/maj-bonne.log")" "1"
check "bonne version : en service" "$(version)" "$V_GOOD"
check "bonne version : serveur sain" "$(health)" "healthy"
check "bonne version : comptes intacts" "$(accounts)" "$ACCOUNTS"
check "bonne version : image désignée par son empreinte" "$(sed -n 's/^FORGENET_IMAGE_DIGEST=//p' "$INSTALL_DIR/.env")" "${DIGEST[$V_GOOD]}"
check "bonne version : application jamais arrêtée" "$(app_started)" "$APP_STARTED"

step "Retour à la sauvegarde faite avant la bonne version"
backup="$(find "$INSTALL_DIR/sauvegardes" -mindepth 1 -maxdepth 1 -type d -name "*-$V_INSTALLED" -printf '%f\n' | sort | tail -n 1)"
[ -n "$backup" ] || die "aucune sauvegarde de la version $V_INSTALLED dans $INSTALL_DIR/sauvegardes"
forgenet restore "$backup" >"$WORK/restore.log" 2>&1 || true
tail -n 3 "$WORK/restore.log"
wait_healthy
check "restauration : version d'alors en service" "$(version)" "$V_INSTALLED"
check "restauration : serveur sain" "$(health)" "healthy"
check "restauration : comptes intacts" "$(accounts)" "$ACCOUNTS"
check "restauration : application jamais arrêtée" "$(app_started)" "$APP_STARTED"

printf '\n%d vérifications, %d en échec\n' "$((pass + fail))" "$fail"
[ "$fail" -eq 0 ]
