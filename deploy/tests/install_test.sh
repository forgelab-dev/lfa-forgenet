#!/usr/bin/env bash
#
# Tests d'install.sh pour l'ADR-0014 (réglages SMTP, premier administrateur
# sans terminal) et l'ADR-0017 (statistiques d'usage), sans root ni Docker :
# les fonctions sont chargées (FORGENET_INSTALL_LIB=1) et écrivent dans un
# dossier temporaire ; compose est remplacé par une doublure. Lancement :
# bash deploy/tests/install_test.sh

set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SCRIPT="$HERE/../install.sh"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

pass=0
fail=0

# run lance write_smtp dans un sous-shell, avec les options données, sur le
# .env de $WORK/install ; sa sortie (erreurs comprises) va dans $WORK/out.
# setsid retire le terminal de contrôle : /dev/tty ne s'ouvre plus, comme
# sous cloud-init, et rien n'est demandé sur le terminal du développeur.
run() {
	# Les apostrophes sont voulues : « $0 » et « $@ » sont ceux du bash lancé.
	# shellcheck disable=SC2016
	FORGENET_INSTALL_LIB=1 FORGENET_DIR="$WORK/install" \
		setsid -w bash -c '. "$0" "$@" && write_smtp' "$SCRIPT" "$@" </dev/null >"$WORK/out" 2>&1
}

value() { sed -n "s/^$1=//p" "$WORK/install/.env" | tail -n 1; }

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

mkdir -p "$WORK/install"
: >"$WORK/install/.env"

# Le mot de passe vient de la variable, jamais d'un argument, et « $ » y
# reste tel quel grâce aux apostrophes.
FORGENET_SMTP_PASSWORD='pa$$ word' run --smtp-host SMTP.Exemple.org --smtp-user forgenet@exemple.org
check "relais écrit" "$(value FORGENET_SMTP_HOST)" "smtp.exemple.org"
check "port par défaut" "$(value FORGENET_SMTP_PORT)" "587"
check "STARTTLS sur 587" "$(value FORGENET_SMTP_TLS)" "starttls"
check "expéditeur pris de l'identifiant" "$(value FORGENET_SMTP_FROM)" "forgenet@exemple.org"
check "mot de passe entre apostrophes" "$(value FORGENET_SMTP_PASSWORD)" "'pa\$\$ word'"
check "mot de passe jamais affiché" "$(grep -c 'pa\$\$ word' "$WORK/out")" "0"
check ".env en 0600" "$(stat -c %a "$WORK/install/.env")" "600"

# Sans --smtp-host, les réglages en place sont gardés.
run
check "réglages gardés à la relance" "$(value FORGENET_SMTP_HOST)" "smtp.exemple.org"

FORGENET_SMTP_PASSWORD=secret run --smtp-host smtp.exemple.org --smtp-port 465 --smtp-user forgenet --smtp-from envois@exemple.org
check "TLS direct sur 465" "$(value FORGENET_SMTP_TLS)" "implicit"
check "expéditeur donné" "$(value FORGENET_SMTP_FROM)" "envois@exemple.org"

FORGENET_SMTP_PASSWORD="avec'apostrophe" run --smtp-host smtp.exemple.org --smtp-user forgenet --smtp-from envois@exemple.org
check "apostrophe refusée" "$(grep -c "apostrophe" "$WORK/out")" "1"
check "réglages précédents intacts après un refus" "$(value FORGENET_SMTP_PASSWORD)" "'secret'"

run --smtp-host smtp.exemple.org --smtp-user forgenet --smtp-from envois@exemple.org
check "pas de terminal ni de variable : refus" "$(grep -c "FORGENET_SMTP_PASSWORD" "$WORK/out")" "1"

run --smtp-host ""
check "envoi coupé" "$(value FORGENET_SMTP_HOST)$(value FORGENET_SMTP_USER)$(value FORGENET_SMTP_PASSWORD)" ""

run --smtp-host smtp.exemple.org --smtp-from envois@exemple.org
check "relais sans identifiant" "$(value FORGENET_SMTP_HOST):$(value FORGENET_SMTP_USER)" "smtp.exemple.org:"

# --- Premier administrateur sans terminal -----------------------------------

# admin lance create_admin sans terminal, avec une doublure de compose qui
# note ses appels dans $WORK/appels et répond comme le serveur : login-link
# affiche un faux lien, --send réussit sauf si ENVOI_ECHOUE=1.
admin() {
	rm -f "$WORK/install/.admin-created" "$WORK/install/premier-acces" "$WORK/appels"
	# shellcheck disable=SC2016
	FORGENET_INSTALL_LIB=1 FORGENET_DIR="$WORK/install" APPELS="$WORK/appels" \
		FORGENET_ADMIN_USER=chef FORGENET_ADMIN_EMAIL=chef@exemple.org \
		setsid -w bash -c '. "$0" && compose() {
			printf "%s\n" "$*" >>"$APPELS"
			case "$*" in
			*"login-link"*"--send"*) [ "${ENVOI_ECHOUE:-0}" != 1 ] || { echo "relais injoignable" >&2; return 1; } ;;
			*"login-link"*) echo "  http://127.0.0.1:8080/acces#JETON-SECRET" ;;
			esac
		} && create_admin' "$SCRIPT" </dev/null >"$WORK/out" 2>&1
}

: >"$WORK/install/.env"
admin
check "compte créé sans mot de passe" "$(grep -c -- 'user create --no-password --username chef' "$WORK/appels")" "1"
check "lien écrit dans premier-acces" "$(grep -c 'acces#JETON-SECRET' "$WORK/install/premier-acces")" "1"
check "premier-acces en 0600" "$(stat -c %a "$WORK/install/premier-acces")" "600"
check "lien jamais affiché" "$(grep -c 'JETON-SECRET' "$WORK/out")" "0"
check "plus de admin-password" "$([ -e "$WORK/install/admin-password" ] && echo présent || echo absent)" "absent"

printf 'FORGENET_SMTP_HOST=smtp.exemple.org\n' >"$WORK/install/.env"
admin
check "avec relais : lien envoyé" "$(grep -c -- 'login-link --username chef --send' "$WORK/appels")" "1"
check "avec relais : pas de fichier" "$([ -e "$WORK/install/premier-acces" ] && echo présent || echo absent)" "absent"

ENVOI_ECHOUE=1 admin
check "envoi refusé : lien écrit dans le fichier" "$(grep -c 'acces#JETON-SECRET' "$WORK/install/premier-acces")" "1"
check "envoi refusé : raison donnée" "$(grep -c 'relais injoignable' "$WORK/out")" "1"
check "envoi refusé : lien jamais affiché" "$(grep -c 'JETON-SECRET' "$WORK/out")" "0"

# --- Réglages du dashboard face à --smtp-host (ADR-0015) --------------------

# smtp_choice lance apply_smtp_choice avec une doublure de compose : « mail
# reset » répond EFFACE (réglages du dashboard effacés) ou non, et chaque appel
# est noté ; wait_healthy est remplacé, faute de Docker.
smtp_choice() {
	rm -f "$WORK/appels"
	# shellcheck disable=SC2016
	FORGENET_INSTALL_LIB=1 FORGENET_DIR="$WORK/install" APPELS="$WORK/appels" \
		setsid -w bash -c '. "$0" "$@" && compose() {
			printf "%s\n" "$*" >>"$APPELS"
			case "$*" in
			*"mail reset"*) if [ "${EFFACE:-0}" = 1 ]; then echo "Réglages d'"'"'envoi du dashboard effacés"; else echo "Aucun réglage"; fi ;;
			esac
		} && wait_healthy() { echo "attente" >>"$APPELS"; } && apply_smtp_choice' "$SCRIPT" "$@" </dev/null >"$WORK/out" 2>&1
}

FORGENET_SMTP_PASSWORD=secret EFFACE=1 smtp_choice --smtp-host smtp.exemple.org --smtp-user forgenet --smtp-from envois@exemple.org
check "--smtp-host efface les réglages du dashboard" "$(grep -c 'exec -T server forgenet-server mail reset' "$WORK/appels")" "1"
check "puis le serveur redémarre pour relire .env" "$(grep -c '^restart server$' "$WORK/appels")" "1"

FORGENET_SMTP_PASSWORD=secret smtp_choice --smtp-host smtp.exemple.org --smtp-user forgenet --smtp-from envois@exemple.org
check "rien à effacer : pas de redémarrage" "$(grep -c '^restart server$' "$WORK/appels")" "0"

smtp_choice
check "sans --smtp-host, les réglages du dashboard restent" "$([ -e "$WORK/appels" ] && cat "$WORK/appels")" ""

# --- Statistiques d'usage (ADR-0017) ----------------------------------------

# Le scénario crée l'administrateur puis règle les statistiques, comme main.
# La doublure de compose répond comme « forgenet-server telemetry » : ETAT est
# le réglage en place, ANCIEN=1 un serveur d'avant la commande, PANNE=1 un
# changement refusé.
cat >"$WORK/statistiques.sh" <<'EOF'
. "$SCRIPT" "$@"
compose() {
	printf '%s\n' "$*" >>"$APPELS"
	case "$*" in
	*"user create --username"*) cat >/dev/null ;;
	*"login-link"*) echo "lien" ;;
	*"telemetry "*)
		if [ "${ANCIEN:-0}" = 1 ]; then echo "commande inconnue : telemetry" >&2; return 2; fi
		case "$*" in
		*" status") echo "Télémétrie ${ETAT:-désactivée}" ;;
		*)
			if [ "${PANNE:-0}" = 1 ]; then echo "base verrouillée" >&2; return 1; fi
			echo "MESSAGE-EXACT"
			;;
		esac
		;;
	esac
}
create_admin
apply_telemetry_choice
echo "SUITE"
EOF

# prepare_stats remet le dossier à l'état d'un serveur neuf, ou déjà installé
# si DEJA=1, et efface les traces du scénario précédent.
prepare_stats() {
	rm -f "$WORK/install/.admin-created" "$WORK/install/premier-acces" "$WORK/appels"
	: >"$WORK/install/.env"
	: >"$WORK/appels"
	[ "${DEJA:-0}" != 1 ] || echo chef >"$WORK/install/.admin-created"
	export FORGENET_INSTALL_LIB=1 FORGENET_DIR="$WORK/install" APPELS="$WORK/appels" SCRIPT
	export FORGENET_ADMIN_USER=chef FORGENET_ADMIN_EMAIL=chef@exemple.org
}

# stats lance le scénario sans terminal, comme sous cloud-init.
stats() (
	prepare_stats
	setsid -w bash "$WORK/statistiques.sh" "$@" </dev/null >"$WORK/out" 2>&1
)

# stats_tty le lance dans un faux terminal (script, de util-linux) : $1 est
# tapé après les deux saisies du mot de passe ; la fin de l'entrée vaut Ctrl-D.
stats_tty() (
	prepare_stats
	saisie="$1"
	shift
	[ "${DEJA:-0}" = 1 ] || saisie="motdepasse\nmotdepasse\n$saisie"
	printf '%b' "$saisie" |
		script -qec "bash $(printf '%q ' "$WORK/statistiques.sh" "$@")" /dev/null >"$WORK/out" 2>&1
)

# changes donne les changements demandés au serveur : « on », « off » ou rien.
changes() { sed -n 's/^exec -T server forgenet-server telemetry \(on\|off\)$/\1/p' "$WORK/appels" | tr -d '\n'; }
seen() { grep -c -- "$1" "$WORK/out"; }

for reponse in o O oui OUI y Yes ' o '; do
	stats_tty "$reponse\n"
	check "réponse « $reponse » : activées" "$(changes)" "on"
done
check "le message exact est montré" "$(seen MESSAGE-EXACT)" "1"
check "la question vient après la création du compte" \
	"$(sed -n 's/.*\(user create\|telemetry on\).*/\1/p' "$WORK/appels" | tr '\n' ',')" "user create,telemetry on,"

for reponse in '' n non ok 1; do
	stats_tty "$reponse\n"
	check "réponse « $reponse » : rien d'activé" "$(seen 'Activer ? \[o/N\]'):$(changes):$(seen SUITE)" "1::1"
done

stats_tty ''
check "Ctrl-D vaut non, l'installation continue" "$(seen 'Activer ? \[o/N\]'):$(changes):$(seen SUITE)" "1::1"

stats
check "sans terminal : ni question ni activation" "$(seen 'Activer ?'):$(changes):$(seen SUITE)" "0::1"

stats --telemetry on
check "--telemetry on sans terminal" "$(changes):$(seen MESSAGE-EXACT)" "on:1"

FORGENET_TELEMETRY=on stats
check "FORGENET_TELEMETRY=on sans terminal" "$(changes)" "on"

stats_tty '' --telemetry on
check "--telemetry on : pas de question" "$(seen 'Activer ?'):$(changes)" "0:on"

stats_tty 'o\n' --telemetry off
check "--telemetry off : pas de question, rien d'activé" "$(seen 'Activer ?'):$(changes):$(seen SUITE)" "0::1"

DEJA=1 stats_tty 'o\n'
check "script relancé : le réglage en place n'est ni demandé ni changé" "$(seen 'Activer ?'):$(changes):$(seen SUITE)" "0::1"

DEJA=1 ETAT=activée stats --telemetry off
check "script relancé avec --telemetry off : coupées" "$(changes)" "off"

ANCIEN=1 stats_tty 'o\n'
check "serveur d'avant la commande : pas de question, pas d'erreur" \
	"$(seen 'Activer ?'):$(seen 'commande inconnue'):$(seen SUITE)" "0:0:1"

ANCIEN=1 stats --telemetry on
check "serveur d'avant la commande : --telemetry on prévient et continue" \
	"$(seen 'commande inconnue'):$(seen '/!\\.*non réglées'):$(seen SUITE)" "1:1:1"

PANNE=1 stats --telemetry on
check "activation refusée : l'installation continue" "$(seen 'base verrouillée'):$(seen '/!\\.*non réglées'):$(seen SUITE)" "1:1:1"

# refus lance le script avec des options qui doivent l'arrêter avant tout.
refus() { FORGENET_INSTALL_LIB=1 bash "$SCRIPT" "$@" </dev/null >"$WORK/out" 2>&1 && echo accepté || echo refusé; }
check "--telemetry peut-être" "$(refus --telemetry peut-être):$(seen 'on ou off')" "refusé:1"
check "--telemetry vide" "$(refus --telemetry ''):$(seen 'on ou off')" "refusé:1"
check "--telemetry avec --update" "$(refus --update --telemetry on):$(seen 'Réglages')" "refusé:1"
check "--telemetry avec --restore" "$(refus --restore hier --telemetry on):$(seen 'Réglages')" "refusé:1"
check "FORGENET_TELEMETRY vide : comme absente" "$(FORGENET_TELEMETRY='' refus --update)" "accepté"

printf '\n%d vérifications, %d en échec\n' "$((pass + fail))" "$fail"
[ "$fail" -eq 0 ]
