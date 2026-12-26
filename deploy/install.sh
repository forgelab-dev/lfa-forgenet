#!/usr/bin/env bash
#
# Installation de ForgeNet sur un serveur Debian ou Ubuntu (ADR-0009).
#
#   curl -fsSLO https://raw.githubusercontent.com/forgelab-dev/lfa-forgenet/v0.17.0/deploy/install.sh # x-release-please-version
#   less install.sh            # relisez avant de lancer en root
#   sudo bash install.sh [--domain forgenet.exemple.org --email vous@exemple.org]
#
# Le script peut être relancé sans risque : il garde la clé de session et le
# compte administrateur déjà créés, et applique seulement ce qui change
# (version, domaine). Options : bash install.sh --help
#
# Ce qu'il fait :
#   1. vérifie le système (Debian/Ubuntu, x86_64 ou ARM64, root, ports 80/443) ;
#   2. installe Docker depuis le dépôt officiel s'il manque (clé vérifiée) ;
#   3. écrit /opt/forgenet : docker-compose.yml, Caddyfile.base et .env (0600),
#      avec une clé de session aléatoire et le groupe du socket Docker ;
#   4. démarre le serveur et Caddy, crée le premier administrateur, puis
#      demande s'il faut activer les statistiques d'usage (non par défaut) ;
#   5. installe la commande d'administration /usr/local/bin/forgenet et range
#      une copie de ce script dans /opt/forgenet (forgenet update, restore).
#
# Il ne touche ni au pare-feu, ni à SSH, ni aux autres conteneurs.

set -euo pipefail
umask 077

readonly REPO_RAW="https://raw.githubusercontent.com/forgelab-dev/lfa-forgenet"
# Empreinte publiée de la clé de signature des paquets Docker.
readonly DOCKER_KEY_FPR="9DC858229FC7DD38854AE2D88D81803C0EBFCD88"

INSTALL_DIR="${FORGENET_DIR:-/opt/forgenet}"
VERSION="${FORGENET_VERSION:-0.17.0}" # x-release-please-version
DOMAIN="${FORGENET_DOMAIN-}"
ACME_EMAIL="${FORGENET_ACME_EMAIL-}"
ADMIN_USER="${FORGENET_ADMIN_USER-}"
ADMIN_EMAIL="${FORGENET_ADMIN_EMAIL-}"
SOURCE_DIR=""
DOMAIN_SET=0
UPDATE=0
RESTORE=""
ROTATE_KEY=0
VERSION_SET=0
EMAIL_SET=0
SMTP_HOST="${FORGENET_SMTP_HOST-}"
SMTP_PORT="${FORGENET_SMTP_PORT:-587}"
SMTP_USER="${FORGENET_SMTP_USER-}"
SMTP_FROM="${FORGENET_SMTP_FROM-}"
SMTP_SET=0
TELEMETRY="${FORGENET_TELEMETRY-}"
ADMIN_CREATED=0
[ -n "${FORGENET_SMTP_HOST+x}" ] && SMTP_SET=1
[ -n "${FORGENET_DOMAIN+x}" ] && DOMAIN_SET=1
[ -n "${FORGENET_ACME_EMAIL+x}" ] && EMAIL_SET=1

info() { printf '\033[1;33m==>\033[0m %s\n' "$*"; }
ok() { printf '\033[1;32m ok\033[0m %s\n' "$*"; }
warn() { printf '\033[1;35m /!\\\033[0m %s\n' "$*" >&2; }
die() {
	printf '\033[1;31merreur :\033[0m %s\n' "$*" >&2
	exit 1
}

usage() {
	cat <<'EOF'
Installation de ForgeNet (Debian, Ubuntu).

Usage : sudo bash install.sh [options]

  --domain NOM        Domaine du dashboard (enregistrement DNS vers ce serveur).
                      Sans domaine, le dashboard s'ouvre par un tunnel SSH.
                      --domain "" retire un domaine déjà configuré.
  --email ADRESSE     Adresse des avis Let's Encrypt (facultative).
  --version X.Y.Z     Version de ForgeNet (défaut : celle publiée avec ce script).
  --update            Met à jour une installation existante : sauvegarde, bascule,
                      retour arrière automatique en cas d'échec. Sans --version,
                      vise la dernière version publiée.
  --restore DOSSIER   Revient à une sauvegarde de /opt/forgenet/sauvegardes
                      (son nom ou son chemin) : base, .env et fichiers
                      d'installation, avec la version qu'ils désignent.
  --rotate-secret-key Change la clé qui chiffre les secrets en base (#209) :
                      sauvegarde, nouvelle clé, secrets rechiffrés d'un bloc,
                      ancienne clé retirée. Reprend une rotation interrompue.
  --smtp-host HÔTE    Relais SMTP pour les e-mails de ForgeNet (ADR-0014).
                      --smtp-host "" coupe l'envoi d'e-mails. Remplace les
                      réglages faits depuis la page Réglages (ADR-0015).
  --smtp-port PORT    587 (STARTTLS, défaut) ou 465 (TLS direct).
  --smtp-user NOM     Identifiant du relais ; le mot de passe est demandé sur
                      le terminal, ou lu dans FORGENET_SMTP_PASSWORD, jamais
                      en argument.
  --smtp-from ADRESSE Expéditeur des e-mails (défaut : --smtp-user, si c'est
                      une adresse).
  --admin-user NOM    Nom du premier administrateur (sinon demandé).
  --admin-email ADR   Adresse du premier administrateur (sinon demandée).
                      Sans terminal, il choisit son mot de passe par un lien
                      de première connexion : envoyé à cette adresse si un
                      relais SMTP est réglé, sinon écrit dans
                      /opt/forgenet/premier-acces (root seul).
  --telemetry on|off  Active ou coupe les statistiques d'usage sans poser la
                      question (ADR-0017). Sans cette option, elle est posée
                      une fois, après la création de l'administrateur ; sans
                      terminal, elles restent désactivées. Se change ensuite
                      dans la page Réglages.
  --dir CHEMIN        Dossier d'installation (défaut : /opt/forgenet).
  --source DOSSIER    Prendre docker-compose.yml et Caddyfile.base dans ce
                      dossier au lieu de les télécharger (tests, hors ligne).
  -h, --help          Cette aide.

Les mêmes réglages sont lus dans FORGENET_DOMAIN, FORGENET_ACME_EMAIL,
FORGENET_VERSION, FORGENET_ADMIN_USER, FORGENET_ADMIN_EMAIL, FORGENET_DIR,
FORGENET_TELEMETRY et FORGENET_SMTP_HOST, _PORT, _USER, _FROM, _PASSWORD.
EOF
}

# has_terminal dit si une question peut être posée, même quand le script
# arrive par un tube.
has_terminal() { [ -r /dev/tty ] && [ -w /dev/tty ] && (: </dev/tty) 2>/dev/null; }

need_value() { [ $# -ge 2 ] || die "l'option $1 attend une valeur (voir --help)"; }

while [ $# -gt 0 ]; do
	case "$1" in
	--domain) need_value "$@"; DOMAIN="$2"; DOMAIN_SET=1; shift 2 ;;
	--email) need_value "$@"; ACME_EMAIL="$2"; EMAIL_SET=1; shift 2 ;;
	--version) need_value "$@"; VERSION="$2"; VERSION_SET=1; shift 2 ;;
	--smtp-host) need_value "$@"; SMTP_HOST="$2"; SMTP_SET=1; shift 2 ;;
	--smtp-port) need_value "$@"; SMTP_PORT="$2"; shift 2 ;;
	--smtp-user) need_value "$@"; SMTP_USER="$2"; shift 2 ;;
	--smtp-from) need_value "$@"; SMTP_FROM="$2"; shift 2 ;;
	--admin-user) need_value "$@"; ADMIN_USER="$2"; shift 2 ;;
	--admin-email) need_value "$@"; ADMIN_EMAIL="$2"; shift 2 ;;
	--telemetry)
		need_value "$@"
		[ -n "$2" ] || die "--telemetry attend on ou off"
		TELEMETRY="$2"
		shift 2
		;;
	--dir) need_value "$@"; INSTALL_DIR="$2"; shift 2 ;;
	--source) need_value "$@"; SOURCE_DIR="$2"; shift 2 ;;
	--update) UPDATE=1; shift ;;
	--restore) need_value "$@"; RESTORE="$2"; shift 2 ;;
	--rotate-secret-key) ROTATE_KEY=1; shift ;;
	-h | --help) usage; exit 0 ;;
	*) die "option inconnue : $1 (voir --help)" ;;
	esac
done

# --- Validation des entrées -------------------------------------------------
# Tout ce qui finit dans .env est vérifié : une valeur avec un saut de ligne
# ou un caractère spécial pourrait y injecter une autre variable.

DOMAIN="$(printf '%s' "$DOMAIN" | tr '[:upper:]' '[:lower:]')"
DOMAIN="${DOMAIN%.}"
if [ -n "$DOMAIN" ] && ! [[ "$DOMAIN" =~ ^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$ ]]; then
	die "domaine invalide : « $DOMAIN » (exemple : forgenet.exemple.org)"
fi
email_re='^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$'
if [ -n "$ACME_EMAIL" ] && ! [[ "$ACME_EMAIL" =~ $email_re ]]; then
	die "adresse Let's Encrypt invalide : « $ACME_EMAIL »"
fi
if [ -n "$SMTP_HOST" ]; then
	SMTP_HOST="$(printf '%s' "$SMTP_HOST" | tr '[:upper:]' '[:lower:]')"
	[[ "$SMTP_HOST" =~ ^[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?$ ]] || die "relais SMTP invalide : « $SMTP_HOST » (exemple : smtp.exemple.org)"
	if ! [[ "$SMTP_PORT" =~ ^[0-9]{1,5}$ ]] || [ "$SMTP_PORT" -lt 1 ] || [ "$SMTP_PORT" -gt 65535 ]; then
		die "port SMTP invalide : « $SMTP_PORT »"
	fi
	if [ -n "$SMTP_USER" ] && ! [[ "$SMTP_USER" =~ ^[A-Za-z0-9._%+@-]{1,254}$ ]]; then
		die "identifiant SMTP invalide : lettres, chiffres et . _ % + @ - seulement"
	fi
	if [ -z "$SMTP_FROM" ] && [[ "$SMTP_USER" =~ $email_re ]]; then
		SMTP_FROM="$SMTP_USER"
	fi
	[[ "$SMTP_FROM" =~ $email_re ]] || die "--smtp-from attend l'adresse d'expéditeur des e-mails (reçu : « $SMTP_FROM »)"
fi
[[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || die "version invalide : « $VERSION » (exemple : 0.1.0)"
# Le dossier finit dans .env et dans la commande forgenet : chemin absolu,
# caractères sûrs seulement.
[[ "$INSTALL_DIR" =~ ^/[A-Za-z0-9._/-]+$ ]] || die "--dir attend un chemin absolu fait de lettres, chiffres, . _ - et / (reçu : « $INSTALL_DIR »)"
if [ -n "$RESTORE" ] && [ "$UPDATE" -eq 1 ]; then
	die "--restore et --update ne vont pas ensemble"
fi
if [ "$ROTATE_KEY" -eq 1 ] && { [ "$UPDATE" -eq 1 ] || [ -n "$RESTORE" ]; }; then
	die "--rotate-secret-key ne va pas avec --update ni --restore : une opération à la fois"
fi
case "$TELEMETRY" in
"" | on | off) ;;
*) die "--telemetry attend on ou off (reçu : « $TELEMETRY »)" ;;
esac
# La mise à jour et la restauration s'arrêtent avant ce réglage : le dire
# vaut mieux que l'ignorer en silence.
if [ -n "$TELEMETRY" ] && { [ "$UPDATE" -eq 1 ] || [ -n "$RESTORE" ]; }; then
	die "--telemetry ne va pas avec --update ni --restore : changez les statistiques d'usage dans la page Réglages du dashboard"
fi

# --- 1. Système ---------------------------------------------------------------

# os_field lit un champ de /etc/os-release sans rien définir dans le script.
os_field() {
	(
		# shellcheck disable=SC1091
		. /etc/os-release
		eval "printf '%s' \"\${$1:-}\""
	)
}

check_system() {
	info "Vérification du système"
	[ "$(id -u)" -eq 0 ] || die "lancez le script en root : sudo bash install.sh"
	[ -r /etc/os-release ] || die "système non reconnu (/etc/os-release absent)"
	# os-release est lu dans un sous-shell : il définit VERSION, NAME, ID…
	# qui écraseraient les variables du script.
	local os_id os_like os_name os_codename ubuntu_codename
	os_id="$(os_field ID)"
	os_like="$(os_field ID_LIKE)"
	os_name="$(os_field PRETTY_NAME)"
	os_codename="$(os_field VERSION_CODENAME)"
	ubuntu_codename="$(os_field UBUNTU_CODENAME)"
	case "$os_id" in
	debian | ubuntu) DISTRO="$os_id" ;;
	*)
		case " $os_like " in
		*" ubuntu "*) DISTRO=ubuntu ;;
		*" debian "*) DISTRO=debian ;;
		*) die "seuls Debian et Ubuntu sont pris en charge (système : ${os_name:-inconnu})" ;;
		esac
		;;
	esac
	# Une dérivée (Mint, Pop!_OS…) utilise les paquets Docker de sa base.
	if [ "$DISTRO" = ubuntu ]; then
		CODENAME="${ubuntu_codename:-$os_codename}"
	else
		CODENAME="$os_codename"
	fi
	[ -n "$CODENAME" ] || die "nom de version du système introuvable dans /etc/os-release"

	case "$(uname -m)" in
	x86_64 | aarch64 | arm64) ;;
	*) die "architecture non prise en charge : $(uname -m) (x86_64 ou ARM64)" ;;
	esac

	local mem_kb
	mem_kb="$(awk '/^MemTotal:/ {print $2}' /proc/meminfo)"
	if [ "${mem_kb:-0}" -lt 1800000 ]; then
		warn "moins de 2 Go de mémoire : ForgeNet fonctionnera, mais à l'étroit"
	fi
	ok "${os_name:-$DISTRO} ($(uname -m))"
}

check_ports() {
	# Sur une relance, les ports sont tenus par notre propre Caddy.
	if command -v docker >/dev/null 2>&1 && [ "$(docker inspect -f '{{.State.Running}}' forgenet-caddy 2>/dev/null || true)" = true ]; then
		return
	fi
	command -v ss >/dev/null 2>&1 || return 0
	local busy
	busy="$(ss -ltnH '( sport = :80 or sport = :443 )' 2>/dev/null || true)"
	if [ -n "$busy" ]; then
		die "les ports 80 ou 443 sont déjà utilisés (un autre serveur web ?) ; Caddy en a besoin :
$busy"
	fi
}

# --- 2. Docker ----------------------------------------------------------------

install_docker() {
	info "Installation de Docker (dépôt officiel download.docker.com)"
	export DEBIAN_FRONTEND=noninteractive
	# needrestart (Ubuntu) ne doit ni questionner ni redémarrer de services ici.
	export NEEDRESTART_SUSPEND=1
	apt-get update -qq
	apt-get install -y -qq ca-certificates curl gnupg >/dev/null

	install -m 0755 -d /etc/apt/keyrings
	local key
	key="$(mktemp)"
	curl -fsSL "https://download.docker.com/linux/${DISTRO}/gpg" -o "$key"
	# On n'ajoute la clé qu'après avoir vérifié son empreinte.
	if ! gpg --show-keys --with-colons "$key" 2>/dev/null | grep -q "^fpr:::::::::${DOCKER_KEY_FPR}:"; then
		rm -f "$key"
		die "la clé de signature téléchargée n'a pas l'empreinte attendue ; installation de Docker arrêtée"
	fi
	install -m 0644 "$key" /etc/apt/keyrings/docker.asc
	rm -f "$key"

	cat >/etc/apt/sources.list.d/docker.sources <<EOF
Types: deb
URIs: https://download.docker.com/linux/${DISTRO}
Suites: ${CODENAME}
Components: stable
Signed-By: /etc/apt/keyrings/docker.asc
EOF
	chmod 0644 /etc/apt/sources.list.d/docker.sources

	apt-get update -qq
	apt-get install -y -qq docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin >/dev/null
	systemctl enable --now docker >/dev/null 2>&1 || true
}

ensure_docker() {
	if ! command -v docker >/dev/null 2>&1; then
		install_docker
	fi
	docker info >/dev/null 2>&1 || die "Docker est installé mais ne répond pas (systemctl status docker)"

	local server major
	server="$(docker version --format '{{.Server.Version}}')"
	major="${server%%.*}"
	[ "${major:-0}" -ge 24 ] 2>/dev/null || die "Docker $server trop ancien : ForgeNet demande Docker 24 ou plus"
	docker compose version >/dev/null 2>&1 || die "le plugin Docker Compose manque (paquet docker-compose-plugin)"
	ok "Docker $server, $(docker compose version --short 2>/dev/null || echo 'Compose')"
}

# --- 3. Fichiers ----------------------------------------------------------------

# download copie un fichier du dossier deploy/ de la version $VERSION (ou de
# --source) dans $2 ; il échoue sans arrêter le script.
download() {
	local name="$1" out="$2"
	if [ -n "$SOURCE_DIR" ]; then
		cp "$SOURCE_DIR/$name" "$out" 2>/dev/null
	else
		curl -fsSL "$REPO_RAW/v${VERSION}/deploy/$name" -o "$out"
	fi
}

fetch_file() {
	local name="$1" dest="$2" tmp
	tmp="$(mktemp)"
	if ! download "$name" "$tmp"; then
		rm -f "$tmp"
		if [ -n "$SOURCE_DIR" ]; then
			die "$SOURCE_DIR/$name introuvable"
		fi
		die "téléchargement de $name impossible pour la version $VERSION (version publiée ?)"
	fi
	install -m 0644 "$tmp" "$dest"
	rm -f "$tmp"
}

# set_env écrit CLÉ=valeur dans .env, en remplaçant la ligne existante.
set_env() {
	local key="$1" value="$2" file="$INSTALL_DIR/.env" tmp
	tmp="$(mktemp "$INSTALL_DIR/.env.XXXXXX")"
	grep -v "^${key}=" "$file" >"$tmp" || true
	printf '%s=%s\n' "$key" "$value" >>"$tmp"
	chmod 0600 "$tmp"
	mv "$tmp" "$file"
}

get_env() { sed -n "s/^$1=//p" "$INSTALL_DIR/.env" | tail -n 1; }

# unset_env retire CLÉ de .env, par le même remplacement atomique que set_env.
unset_env() {
	local key="$1" file="$INSTALL_DIR/.env" tmp
	tmp="$(mktemp "$INSTALL_DIR/.env.XXXXXX")"
	grep -v "^${key}=" "$file" >"$tmp" || true
	chmod 0600 "$tmp"
	mv "$tmp" "$file"
}

# new_secret_key tire une clé de 32 octets, en 64 caractères hexadécimaux.
new_secret_key() { head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n'; }

write_files() {
	info "Fichiers d'installation dans $INSTALL_DIR"
	install -d -m 0750 "$INSTALL_DIR"
	fetch_file docker-compose.yml "$INSTALL_DIR/docker-compose.yml"
	fetch_file Caddyfile.base "$INSTALL_DIR/Caddyfile.base"

	local env="$INSTALL_DIR/.env"
	if [ ! -f "$env" ]; then
		: >"$env"
		chmod 0600 "$env"
	fi
	chown root:root "$env"
	chmod 0600 "$env"

	# La clé de session n'est créée qu'une fois : la changer déconnecterait
	# tout le monde à chaque relance.
	if [ -z "$(get_env FORGENET_JWT_SECRET)" ]; then
		set_env FORGENET_JWT_SECRET "$(head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')"
		ok "clé de session générée"
	fi
	# La clé des secrets réglés depuis le dashboard (ADR-0015), comme le mot
	# de passe du relais SMTP. Créée une fois : la changer les rendrait
	# illisibles. Distincte de la clé de session, qu'on change pour fermer
	# toutes les sessions.
	if [ -z "$(get_env FORGENET_SECRET_KEY)" ]; then
		set_env FORGENET_SECRET_KEY "$(new_secret_key)"
		ok "clé des secrets générée"
	fi
	set_env FORGENET_VERSION "$VERSION"
	set_env FORGENET_IMAGE_DIGEST "$(release_digest)"
	set_env FORGENET_INSTALL_DIR "$INSTALL_DIR"
	set_env DOCKER_GID "$(stat -c %g /var/run/docker.sock)"

	# Domaine et adresse : ceux de la ligne de commande, sinon ceux déjà en place.
	if [ "$DOMAIN_SET" -eq 1 ]; then
		set_env FORGENET_DOMAIN "$DOMAIN"
	else
		DOMAIN="$(get_env FORGENET_DOMAIN)"
		[ -n "$(get_env FORGENET_DOMAIN)" ] || set_env FORGENET_DOMAIN ""
	fi
	if [ "$EMAIL_SET" -eq 1 ]; then
		set_env FORGENET_ACME_EMAIL "$ACME_EMAIL"
	else
		[ -n "$(get_env FORGENET_ACME_EMAIL)" ] || set_env FORGENET_ACME_EMAIL ""
	fi
	write_smtp
	ok "docker-compose.yml, Caddyfile.base, .env (0600)"
}

# write_smtp écrit les réglages du relais (ADR-0014) quand --smtp-host est
# donné, sinon garde ceux en place. Le mot de passe ne passe jamais par un
# argument : il resterait dans l'historique du shell et dans ps.
write_smtp() {
	local key
	if [ "$SMTP_SET" -eq 0 ]; then
		for key in FORGENET_SMTP_HOST FORGENET_SMTP_PORT FORGENET_SMTP_TLS FORGENET_SMTP_USER FORGENET_SMTP_PASSWORD FORGENET_SMTP_FROM; do
			grep -q "^${key}=" "$INSTALL_DIR/.env" || set_env "$key" ""
		done
		return
	fi
	if [ -z "$SMTP_HOST" ]; then
		for key in FORGENET_SMTP_HOST FORGENET_SMTP_PORT FORGENET_SMTP_TLS FORGENET_SMTP_USER FORGENET_SMTP_PASSWORD FORGENET_SMTP_FROM; do
			set_env "$key" ""
		done
		ok "envoi d'e-mails coupé"
		return
	fi

	local password="" tls=starttls
	[ "$SMTP_PORT" = 465 ] && tls=implicit
	if [ -n "$SMTP_USER" ]; then
		password="${FORGENET_SMTP_PASSWORD-}"
		if [ -z "$password" ]; then
			if ! has_terminal; then
				die "pas de terminal : passez le mot de passe du relais dans FORGENET_SMTP_PASSWORD"
			fi
			printf 'Mot de passe du relais SMTP (%s) : ' "$SMTP_USER" >/dev/tty
			IFS= read -rs password </dev/tty
			printf '\n' >/dev/tty
		fi
		[ -n "$password" ] || die "mot de passe du relais vide"
		# Entre apostrophes, Compose lit la valeur telle quelle, « $ » compris ;
		# une apostrophe ou un saut de ligne casserait la ligne.
		case "$password" in
		*"'"* | *$'\n'* | *$'\r'*) die "le mot de passe du relais ne peut pas contenir d'apostrophe ni de saut de ligne" ;;
		esac
	fi
	set_env FORGENET_SMTP_HOST "$SMTP_HOST"
	set_env FORGENET_SMTP_PORT "$SMTP_PORT"
	set_env FORGENET_SMTP_TLS "$tls"
	set_env FORGENET_SMTP_USER "$SMTP_USER"
	if [ -n "$password" ]; then
		set_env FORGENET_SMTP_PASSWORD "'$password'"
	else
		set_env FORGENET_SMTP_PASSWORD ""
	fi
	set_env FORGENET_SMTP_FROM "$SMTP_FROM"
	unset password
	ok "envoi d'e-mails par $SMTP_HOST:$SMTP_PORT ($tls) ; à essayer depuis le dashboard"
}

# release_digest lit l'empreinte de l'image dans la fiche de la release
# (ADR-0011) : l'installation tire alors l'image exacte signée par la CI, pas
# seulement une étiquette. Sans fiche (v0.1.0), l'étiquette seule est gardée.
release_digest() {
	local url="https://github.com/forgelab-dev/lfa-forgenet/releases/download/v${VERSION}/forgenet-release.json"
	local fiche digest
	if ! fiche="$(curl -fsSL --max-time 30 "$url" 2>/dev/null)"; then
		warn "fiche de la release v${VERSION} introuvable : image désignée par son étiquette seule"
		return 0
	fi
	digest="$(printf '%s\n' "$fiche" | sed -n 's/.*"digest": *"\(sha256:[0-9a-f]\{64\}\)".*/\1/p' | head -n 1)"
	if [ -z "$digest" ] || ! printf '%s' "$fiche" | grep -q '"image": *"ghcr.io/forgelab-dev/forgenet-server"' ||
		! printf '%s' "$fiche" | grep -q "\"version\": *\"${VERSION}\""; then
		die "fiche de la release v${VERSION} invalide : installation arrêtée"
	fi
	printf '%s' "$digest"
}

# --- 4. Démarrage et administrateur ---------------------------------------------

compose() { docker compose --project-directory "$INSTALL_DIR" -f "$INSTALL_DIR/docker-compose.yml" "$@"; }

start_stack() {
	info "Démarrage de ForgeNet $VERSION"
	if ! compose up -d --pull missing --remove-orphans; then
		die "démarrage impossible. Si l'image ghcr.io/forgelab-dev/forgenet-server:$VERSION est introuvable, cette version n'est pas publiée."
	fi

	wait_healthy
	ok "serveur et Caddy démarrés"
}

wait_healthy() {
	local status=""
	for _ in $(seq 1 60); do
		status="$(docker inspect -f '{{.State.Health.Status}}' forgenet-server 2>/dev/null || true)"
		[ "$status" = healthy ] && break
		sleep 2
	done
	if [ "$status" != healthy ]; then
		compose logs --tail 30 server >&2 || true
		die "le serveur ne répond pas après 2 minutes (état : ${status:-inconnu}) ; journaux ci-dessus"
	fi
}

# apply_smtp_choice fait l'emporter les options --smtp-* sur les réglages faits
# depuis le dashboard (ADR-0015) : la dernière action explicite gagne. Le
# serveur les garde en mémoire : il redémarre pour relire .env.
apply_smtp_choice() {
	[ "$SMTP_SET" -eq 1 ] || return 0
	local out
	if ! out="$(compose exec -T server forgenet-server mail reset)"; then
		warn "réglages d'envoi du dashboard non effacés (message ci-dessus) : ils l'emportent sur --smtp-host ; « Revenir aux réglages du serveur » dans Réglages les efface"
		return 0
	fi
	case "$out" in
	*"effacés"*)
		info "Réglages d'envoi du dashboard remplacés par ceux de --smtp-host"
		compose restart server >/dev/null || die "redémarrage du serveur impossible"
		wait_healthy
		ok "serveur redémarré avec les réglages d'envoi de .env"
		;;
	esac
}

# ask lit une réponse sur le terminal, même quand le script arrive par un tube.
# Ctrl-D vaut une réponse vide.
ask() {
	local prompt="$1" reply
	printf '%s' "$prompt" >/dev/tty
	IFS= read -r reply </dev/tty || printf '\n' >/dev/tty
	printf '%s' "$reply"
}

create_admin() {
	local marker="$INSTALL_DIR/.admin-created"
	if [ -f "$marker" ]; then
		ok "administrateur déjà créé ($(cat "$marker"))"
		return
	fi
	info "Création du premier administrateur"

	local interactive=0
	if has_terminal; then
		interactive=1
	fi
	if [ -z "$ADMIN_USER" ]; then
		[ "$interactive" -eq 1 ] || die "pas de terminal : passez --admin-user et --admin-email"
		ADMIN_USER="$(ask "Nom d'utilisateur [admin] : ")"
		ADMIN_USER="${ADMIN_USER:-admin}"
	fi
	if [ -z "$ADMIN_EMAIL" ]; then
		[ "$interactive" -eq 1 ] || die "pas de terminal : passez --admin-email"
		ADMIN_EMAIL="$(ask "Adresse email : ")"
	fi
	[[ "$ADMIN_USER" =~ ^[A-Za-z0-9._-]{3,32}$ ]] || die "nom d'utilisateur invalide : 3 à 32 caractères parmi lettres, chiffres, . _ -"
	[[ "$ADMIN_EMAIL" =~ $email_re ]] || die "adresse email invalide : « $ADMIN_EMAIL »"

	if [ "$interactive" -eq 1 ]; then
		local password confirm
		while :; do
			printf 'Mot de passe (8 caractères au moins) : ' >/dev/tty
			IFS= read -rs password </dev/tty
			printf '\nConfirmation : ' >/dev/tty
			IFS= read -rs confirm </dev/tty
			printf '\n' >/dev/tty
			if [ "${#password}" -lt 8 ]; then
				warn "mot de passe trop court"
			elif [ "$password" != "$confirm" ]; then
				warn "les deux saisies diffèrent"
			else
				break
			fi
		done
		if ! printf '%s\n' "$password" | compose exec -T server forgenet-server user create \
			--username "$ADMIN_USER" --email "$ADMIN_EMAIL" --role admin; then
			die "création de l'administrateur impossible (message ci-dessus)"
		fi
		unset password confirm
	else
		# Sans terminal, aucun mot de passe n'est tiré : l'administrateur
		# choisira le sien par un lien à usage unique (ADR-0014).
		if ! compose exec -T server forgenet-server user create --no-password \
			--username "$ADMIN_USER" --email "$ADMIN_EMAIL" --role admin >/dev/null; then
			die "création de l'administrateur impossible (message ci-dessus)"
		fi
	fi
	printf '%s\n' "$ADMIN_USER" >"$marker"
	chmod 0600 "$marker"
	ADMIN_CREATED=1
	[ "$interactive" -eq 1 ] || first_login_link
}

# first_login_link fait le lien de première connexion de l'administrateur :
# envoyé par e-mail si un relais est réglé, sinon écrit dans un fichier root.
# Le lien ne s'affiche jamais : sans terminal, la sortie part dans le journal
# de cloud-init.
first_login_link() {
	local file="$INSTALL_DIR/premier-acces"
	if [ -n "$(get_env FORGENET_SMTP_HOST)" ]; then
		if compose exec -T server forgenet-server user login-link --username "$ADMIN_USER" --send >/dev/null; then
			ok "lien de première connexion envoyé à l'adresse de l'administrateur (valable 24 heures)"
			return
		fi
		warn "l'e-mail n'est pas parti (raison ci-dessus) : le lien est écrit dans $file à la place"
	fi
	if ! (umask 077 && compose exec -T server forgenet-server user login-link --username "$ADMIN_USER" >"$file.tmp"); then
		rm -f "$file.tmp"
		die "lien de première connexion impossible (message ci-dessus) ; refaites-le avec : sudo forgenet user login-link --username $ADMIN_USER"
	fi
	chmod 0600 "$file.tmp"
	mv -f "$file.tmp" "$file"
	warn "lien de première connexion dans $file, lisible par root seul et valable 24 heures : sudo cat $file"
}

# apply_telemetry_choice règle les statistiques d'usage (ADR-0017) : --telemetry
# l'emporte, sinon la question est posée une seule fois, juste après la
# création de l'administrateur. Relancer le script ou le mettre à jour ne la
# repose jamais. Un échec prévient sans arrêter : ForgeNet est déjà installé
# et marche sans elles.
apply_telemetry_choice() {
	local choice="$TELEMETRY" state reply
	if [ -z "$choice" ]; then
		if [ "$ADMIN_CREATED" -eq 0 ] || [ "$UPDATE" -eq 1 ] || ! has_terminal; then
			return 0
		fi
		# Une version d'avant ce réglage ne connaît pas la commande : pas de
		# question dont la réponse resterait sans effet.
		server_telemetry status >/dev/null 2>&1 || return 0
		cat >/dev/tty <<'EOF'

Statistiques d'usage (facultatif)
Une fois par jour, ForgeNet peut envoyer un identifiant tiré au hasard,
sa version et son architecture, rien d'autre, pour que l'équipe sache
combien d'installations sont actives. Vous pourrez changer d'avis à tout
moment dans Réglages.
EOF
		reply="$(ask "Activer ? [o/N] : ")"
		case "${reply//[[:space:]]/}" in
		[oO] | [oO][uU][iI] | [yY] | [yY][eE][sS]) choice=on ;;
		*)
			ok "statistiques d'usage désactivées : rien ne part"
			return 0
			;;
		esac
	fi
	if ! state="$(server_telemetry status)"; then
		warn "statistiques d'usage non réglées (message ci-dessus) : ForgeNet $VERSION ne connaît peut-être pas encore ce réglage"
		return 0
	fi
	# Rien à couper : la commande parlerait d'une demande d'effacement au
	# point de collecte, qui n'a jamais rien reçu.
	if [ "$choice" = off ] && [[ "$state" = *"désactivée"* ]]; then
		ok "statistiques d'usage désactivées : rien ne part"
		return 0
	fi
	if ! server_telemetry "$choice"; then
		warn "statistiques d'usage non réglées (message ci-dessus) : vous pouvez les changer dans la page Réglages du dashboard"
	fi
}

# server_telemetry lance « forgenet-server telemetry » dans le conteneur ;
# « on » affiche le message exact et l'adresse qui le reçoit.
server_telemetry() { compose exec -T server forgenet-server telemetry "$1" </dev/null; }

check_dns() {
	[ -n "$DOMAIN" ] || return 0
	if ! getent ahosts "$DOMAIN" >/dev/null 2>&1; then
		warn "$DOMAIN ne se résout pas encore : créez l'enregistrement DNS (A ou AAAA) vers ce serveur ; Caddy obtiendra le certificat dès qu'il pointera ici"
	fi
}

summary() {
	echo
	info "ForgeNet $VERSION est installé"
	if [ -n "$DOMAIN" ]; then
		echo "    Dashboard : https://$DOMAIN"
		echo "    Le certificat HTTPS est obtenu automatiquement dès que le DNS pointe ici."
	else
		echo "    Pas de domaine : le dashboard n'écoute que sur ce serveur (127.0.0.1:8080)."
		echo "    Depuis votre ordinateur, ouvrez un tunnel SSH :"
		echo "        ssh -N -L 8080:127.0.0.1:8080 ${SUDO_USER:-utilisateur}@<adresse-du-serveur>"
		echo "    puis ouvrez http://localhost:8080"
		echo "    Pour un domaine plus tard : sudo bash install.sh --domain forgenet.exemple.org"
	fi
	echo "    Administration : forgenet status, forgenet logs, sudo forgenet update (forgenet help)"
	echo "    Fichiers : $INSTALL_DIR (gardez .env secret : il contient la clé de session)"
	echo "    Pare-feu : seuls 22 (SSH), 80 et 443 ont besoin d'être ouverts."
}

# --- 5. Commande d'administration ------------------------------------------------

readonly COMMAND_PATH=/usr/local/bin/forgenet

# place_file écrit $1 à la place de $2 par un renommage : un script en cours
# d'exécution (forgenet update lance la copie d'install.sh) garde l'ancien
# fichier ouvert au lieu de lire un fichier réécrit sous lui.
place_file() {
	local src="$1" dest="$2" mode="$3" tmp
	tmp="$(mktemp "$(dirname "$dest")/.forgenet.XXXXXX")"
	cat "$src" >"$tmp"
	chmod "$mode" "$tmp"
	mv -f "$tmp" "$dest"
}

# install_command installe la commande forgenet de la version $VERSION et
# range une copie d'install.sh dans le dossier d'installation, que
# « forgenet update » et « forgenet restore » relancent (#71). Elle n'arrête
# jamais le script : une version publiée avant la commande ne l'a pas, et
# ForgeNet marche sans elle.
install_command() {
	local tmp_cmd tmp_installer
	tmp_cmd="$(mktemp)"
	tmp_installer="$(mktemp)"
	# L'absence est un cas prévu : pas de message de curl.
	if ! download forgenet "$tmp_cmd" 2>/dev/null || ! download install.sh "$tmp_installer" 2>/dev/null ||
		! grep -q '^readonly DEFAULT_DIR=' "$tmp_cmd"; then
		rm -f "$tmp_cmd" "$tmp_installer"
		if [ -f "$COMMAND_PATH" ]; then
			warn "la version $VERSION n'a pas de commande forgenet : celle en place est gardée"
		else
			warn "la version $VERSION n'a pas de commande forgenet : ForgeNet marche sans elle"
		fi
		return 0
	fi
	# Le dossier a été validé : ni « | » ni « & » ni « \ » à échapper pour sed.
	sed -i "s|^readonly DEFAULT_DIR=.*|readonly DEFAULT_DIR=\"$INSTALL_DIR\"|" "$tmp_cmd"
	install -d -m 0755 "$(dirname "$COMMAND_PATH")"
	place_file "$tmp_cmd" "$COMMAND_PATH" 0755
	place_file "$tmp_installer" "$INSTALL_DIR/install.sh" 0700
	rm -f "$tmp_cmd" "$tmp_installer"
	ok "commande $COMMAND_PATH (aide : forgenet help)"
}

# Première version dont le serveur sait se mettre à jour lui-même (ADR-0011).
readonly SELF_UPDATE_SINCE="0.2.0"

# version_ge A B : vrai si A >= B (versions X.Y.Z, suffixe de pré-version ignoré).
version_ge() {
	[ "$(printf '%s\n%s\n' "${1%%-*}" "${2%%-*}" | sort -V | head -n 1)" = "${2%%-*}" ]
}

# Sauvegardes gardées, comme le moteur de mise à jour du serveur.
readonly BACKUP_KEEP=5

# backup_installed copie la base, .env et les fichiers d'installation avant
# qu'une version d'avant 0.2.0 soit réinstallée par ce script : même dossier
# et même format que les sauvegardes du serveur (ADR-0011), qui les tient
# ensuite dans son décompte. Le serveur est arrêté le temps de la copie, pour
# une base cohérente, puis relancé tout de suite : si la suite échoue,
# l'ancienne version reste en service. Les sites déployés ne s'arrêtent pas.
backup_installed() {
	local from="$1"
	if ! docker container inspect forgenet-server >/dev/null 2>&1; then
		warn "aucun conteneur forgenet-server : pas de base à sauvegarder"
		return 0
	fi
	local root="$INSTALL_DIR/sauvegardes" dir
	dir="$root/$(date -u +%Y%m%d-%H%M%S)-$(printf '%s' "$from" | tr -c '0-9a-z.-' '_')"
	info "Sauvegarde de la base et de la configuration ($from)"
	mkdir -p "$root"
	mkdir -m 0700 "$dir"
	local was_running
	was_running="$(docker inspect -f '{{.State.Running}}' forgenet-server)"
	docker stop -t 30 forgenet-server >/dev/null || die "arrêt du serveur impossible : rien n'a été modifié"
	local name
	for name in forgenet.db forgenet.db-wal forgenet.db-shm; do
		docker cp -q "forgenet-server:/var/lib/forgenet/$name" "$dir/$name" 2>/dev/null || true
	done
	if [ "$was_running" = true ]; then
		docker start forgenet-server >/dev/null || die "le serveur ne redémarre pas après la copie : docker start forgenet-server"
	fi
	[ -f "$dir/forgenet.db" ] || die "base introuvable dans le conteneur : réinstallation arrêtée, rien n'a été modifié"
	for name in .env docker-compose.yml Caddyfile.base; do
		if [ -f "$INSTALL_DIR/$name" ]; then
			cp -p "$INSTALL_DIR/$name" "$dir/$name"
		fi
	done
	# Les noms commencent par la date : l'ordre alphabétique est chronologique.
	local old
	find "$root" -mindepth 1 -maxdepth 1 -type d -printf '%f\n' | sort | head -n "-$BACKUP_KEEP" |
		while IFS= read -r old; do rm -rf -- "${root:?}/$old"; done
	ok "sauvegarde : $dir"
	printf '    Pour y revenir : arrêtez le serveur, remettez ces fichiers en place\n'
	printf '    (voir « Revenir à une sauvegarde » dans le README), puis relancez.\n'
}

# run_update confie la mise à jour au serveur en place quand il sait la faire :
# sauvegarde, bascule, santé, retour arrière automatique. Sinon, ce script
# réinstalle simplement la version qu'il porte, comme avant.
run_update() {
	[ -f "$INSTALL_DIR/.env" ] || die "aucune installation dans $INSTALL_DIR : lancez install.sh sans --update"
	local installed
	installed="$(docker exec forgenet-server forgenet-server -version 2>/dev/null | awk '{print $2}')"
	if [ -z "$installed" ] || ! version_ge "$installed" "$SELF_UPDATE_SINCE"; then
		warn "la version installée (${installed:-inconnue}) ne sait pas encore se mettre à jour : réinstallation vers $VERSION par ce script"
		backup_installed "${installed:-inconnue}"
		return 1
	fi
	local to="latest"
	[ "$VERSION_SET" -eq 1 ] && to="$VERSION"
	info "Mise à jour de ForgeNet $installed (vers : $to)"
	local started
	started="$(docker exec forgenet-server forgenet-server update start --to "$to")" || die "mise à jour refusée (message ci-dessus)"
	printf '%s\n' "$started"
	# Déjà à jour : rien n'a été lancé, mais la commande forgenet est remise
	# au niveau de la version en place.
	case "$started" in *"Mise à jour lancée"*) ;; *) refresh_command; exit 0 ;; esac
	sleep 2
	# Le conteneur reste après la fin : ses journaux se lisent jusqu'au bout.
	docker logs -f forgenet-updater 2>&1 || true
	local state reason
	state="$(docker exec forgenet-server cat /var/lib/forgenet/maj/etat.json 2>/dev/null || true)"
	reason="$(printf '%s\n' "$state" | sed -n 's/^ *"raison": "\(.*\)",*$/\1/p')"
	case "$state" in
	*'"resultat": "reussie"'*)
		ok "mise à jour terminée : $(docker exec forgenet-server forgenet-server -version)"
		refresh_command
		;;
	*'"resultat": "annulee"'*) die "mise à jour annulée, retour à $installed : ${reason:-raison inconnue}" ;;
	*) die "mise à jour en échec : ${reason:-état illisible}" ;;
	esac
	exit 0
}

# refresh_command installe la commande forgenet de la version en place,
# lue dans .env après la mise à jour.
refresh_command() {
	local installed
	installed="$(get_env FORGENET_VERSION)"
	[[ "$installed" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]] || return 0
	VERSION="$installed"
	install_command
}

# restore_backup remet une sauvegarde faite par ce script ou par le serveur
# (même format) : la base dans le volume du serveur, puis .env et les fichiers
# d'installation, qui ramènent la version d'alors. La copie dans le volume
# passe par un conteneur de l'image en place, qui a déjà sh : rien à
# télécharger, et la base garde le propriétaire du dossier de données.
restore_backup() {
	[ "$(id -u)" -eq 0 ] || die "lancez le script en root : sudo bash install.sh --restore …"
	[ -f "$INSTALL_DIR/.env" ] || die "aucune installation dans $INSTALL_DIR"
	local dir="$RESTORE"
	[[ "$dir" = /* ]] || dir="$INSTALL_DIR/sauvegardes/$dir"
	dir="${dir%/}"
	if [ ! -f "$dir/forgenet.db" ] || [ ! -f "$dir/.env" ]; then
		die "$dir n'est pas une sauvegarde ForgeNet (forgenet.db et .env attendus) ; elles sont dans $INSTALL_DIR/sauvegardes"
	fi
	local image
	image="$(docker inspect -f '{{.Config.Image}}' forgenet-server 2>/dev/null)" || die "conteneur forgenet-server introuvable"
	VERSION="$(sed -n 's/^FORGENET_VERSION=//p' "$dir/.env" | head -n 1)"
	info "Retour à la sauvegarde $(basename "$dir") (ForgeNet ${VERSION:-?})"
	compose stop server
	# shellcheck disable=SC2016 # développé par le sh du conteneur
	docker run --rm --user 0 --entrypoint sh --volumes-from forgenet-server \
		-v "$dir:/sauvegarde:ro" "$image" -c '
			set -e
			cd /var/lib/forgenet
			rm -f forgenet.db-wal forgenet.db-shm
			for f in forgenet.db forgenet.db-wal forgenet.db-shm; do
				if [ -f "/sauvegarde/$f" ]; then cp "/sauvegarde/$f" "$f"; fi
			done
			chown "$(stat -c %u:%g .)" forgenet.db*' ||
		die "copie de la base impossible ; le serveur est arrêté : relancez-le avec docker start forgenet-server"
	local name
	for name in .env docker-compose.yml Caddyfile.base; do
		if [ -f "$dir/$name" ]; then
			cp -p "$dir/$name" "$INSTALL_DIR/$name"
		fi
	done
	start_stack
	ok "ForgeNet est revenu à la sauvegarde $(basename "$dir")"
}

# rotate_secret_key change la clé des secrets sans jamais rendre un secret
# illisible (#209). À chaque étape, le serveur relancé lit tout :
#   1. sauvegarde de la base et de .env, comme avant une mise à jour ;
#   2. .env reçoit la nouvelle clé et garde l'ancienne en clé précédente ;
#   3. les secrets sont rechiffrés d'un bloc, serveur arrêté, par un conteneur
#      jetable de l'image en place ; les clés passent par l'entrée standard ;
#   4. l'ancienne clé est retirée de .env, puis le serveur redémarre.
# Si .env porte déjà une clé précédente, une rotation a été interrompue : elle
# est reprise avec les mêmes clés plutôt que d'en tirer une nouvelle.
rotate_secret_key() {
	[ "$(id -u)" -eq 0 ] || die "lancez le script en root : sudo forgenet secrets rotate"
	[ -f "$INSTALL_DIR/.env" ] || die "aucune installation dans $INSTALL_DIR"
	local current previous image
	current="$(get_env FORGENET_SECRET_KEY)"
	previous="$(get_env FORGENET_SECRET_KEY_PREVIOUS)"
	[ -n "$current" ] || die "aucune clé des secrets dans $INSTALL_DIR/.env : rien à changer (une mise à jour la crée)"
	image="$(docker inspect -f '{{.Config.Image}}' forgenet-server 2>/dev/null)" || die "conteneur forgenet-server introuvable"
	if [ -n "$previous" ] && [ "$previous" = "$current" ]; then
		# Arrêt entre les deux écritures de .env : l'ancienne clé est gardée,
		# la nouvelle n'a jamais été écrite, et rien n'a été rechiffré.
		info "Reprise de la rotation de la clé des secrets interrompue avant la nouvelle clé"
		current="$(new_secret_key)"
		set_env FORGENET_SECRET_KEY "$current"
	elif [ -n "$previous" ]; then
		info "Reprise de la rotation de la clé des secrets interrompue"
	else
		backup_installed "rotation-cle"
		previous="$current"
		current="$(new_secret_key)"
		set_env FORGENET_SECRET_KEY_PREVIOUS "$previous"
		set_env FORGENET_SECRET_KEY "$current"
		info "Nouvelle clé des secrets écrite dans $INSTALL_DIR/.env, l'ancienne gardée le temps de la rotation"
	fi
	# Le volume de données seul : ni le socket Docker ni rien d'autre du serveur.
	local volume
	volume="$(docker inspect -f '{{range .Mounts}}{{if eq .Destination "/var/lib/forgenet"}}{{.Name}}{{end}}{{end}}' forgenet-server)"
	[ -n "$volume" ] || die "volume de données de forgenet-server introuvable"
	compose stop server
	if ! printf '%s\n%s\n' "$previous" "$current" |
		docker run --rm -i --network none --cap-drop ALL --security-opt no-new-privileges \
			-v "$volume:/var/lib/forgenet" "$image" secrets rotate; then
		start_stack
		die "rotation impossible (message ci-dessus) : aucun secret n'a changé, le serveur lit les deux clés ; relancez sudo forgenet secrets rotate une fois la cause corrigée"
	fi
	unset_env FORGENET_SECRET_KEY_PREVIOUS
	start_stack
	ok "clé des secrets changée, l'ancienne est retirée de $INSTALL_DIR/.env"
	printf '    Une sauvegarde faite avant cette rotation se restaure avec son propre .env,\n'
	printf '    qui porte la clé d'"'"'alors : « sudo forgenet restore » remet les deux ensemble.\n'
}

main() {
	if [ -n "$RESTORE" ]; then
		restore_backup
		exit 0
	fi
	if [ "$ROTATE_KEY" -eq 1 ]; then
		rotate_secret_key
		exit 0
	fi
	if [ "$UPDATE" -eq 1 ]; then
		run_update || true
	fi
	check_system
	ensure_docker
	check_ports
	write_files
	start_stack
	apply_smtp_choice
	install_command
	create_admin
	apply_telemetry_choice
	check_dns
	summary
}

# FORGENET_INSTALL_LIB=1 charge les fonctions sans rien lancer : réservé aux
# tests (deploy/tests/install_test.sh). Par défaut, le script s'exécute, y
# compris lu par un tube (curl | bash).
if [ "${FORGENET_INSTALL_LIB:-0}" != 1 ]; then
	main
fi
