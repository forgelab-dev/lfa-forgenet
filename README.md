<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/media/logo/forgenet-symbole-fond-sombre.svg">
  <img src="docs/media/logo/forgenet-symbole-fond-clair.svg" width="88" height="88" alt="">
</picture>

# ForgeNet

**Le cloud souverain, self-hosted, qui ne quitte jamais vos serveurs.**

Déployez, publiez en HTTPS, surveillez et mettez à jour vos services depuis un dashboard en français, sur votre propre serveur : rien ne part vers un cloud tiers sans votre accord.

[![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![React](https://img.shields.io/badge/React-Vite-61DAFB?logo=react&logoColor=white)](https://react.dev)
[![Flutter](https://img.shields.io/badge/Flutter-Mobile-02569B?logo=flutter&logoColor=white)](https://flutter.dev)
[![Status](https://img.shields.io/static/v1?label=statut&message=alpha%20v0.18.0&color=orange)](#-état-du-projet) <!-- x-release-please-version -->

**Français** · [English](README.en.md)

[État](#-état-du-projet) · [Installation](#-installation) · [Comparatif](#-pourquoi-pas-coolify-ou-dokploy-) · [Où va ForgeNet](#-où-va-forgenet) · [Architecture](#-architecture) · [Contribuer](#%E2%80%8D-contribuer) · [Soutenir](#%EF%B8%8F-soutenir-le-projet)

</div>

---

## 🚧 État du projet

> **Alpha — v0.18.0.** <!-- x-release-please-version --> ForgeNet s'installe, se tient en main et se met à jour depuis son dashboard, mais l'API, la configuration et les données peuvent encore changer d'une version à l'autre sans migration garantie. Essayez-le sur un serveur de test, pas encore en production.
>
> ⭐ Mettez une étoile pour suivre l'avancement, ou suivez la [feuille de route de la 1.0](https://github.com/forgelab-dev/lfa-forgenet/milestones) et ses [critères de sortie](https://github.com/forgelab-dev/lfa-forgenet/issues/215). Ce qui change d'une version à l'autre est dans le [CHANGELOG](CHANGELOG.md).

<p align="center">
  <img src="docs/media/demo.gif" width="860" alt="Démonstration sur un VPS de test : connexion, déploiement d'une stack Docker Compose suivi en direct, puis écran Surveillance avec les mesures du serveur et des conteneurs">
</p>

**Ce que fait ForgeNet aujourd'hui** :

- **Installation en une commande** sur Debian ou Ubuntu, x86_64 ou ARM64 : le serveur et Caddy en conteneurs durcis, image signée (voir [Installation](#-installation)).
- **Déploiements Docker Compose** depuis le dashboard : mis en file, suivis en direct avec leur journal, repris au redémarrage du serveur ; état réel de chaque stack, suppression avec ou sans ses volumes.
- **Marketplace** : un catalogue d'applications dans le dashboard. Le formulaire d'un template vérifie les valeurs avant l'installation, les mots de passe laissés vides sont générés et montrés une seule fois, et l'application installée apparaît dans Déploiements. Sept applications sont disponibles : Adminer, Gitea, MySQL, PostgreSQL, Redis (Valkey), RustFS et Uptime Kuma. Le [guide des templates](templates/README.md) explique comment en ajouter une.
- **Domaines et HTTPS** : un domaine par service, certificat Let's Encrypt et redirection HTTPS par Caddy, rechargé à chaque changement. Chaque jour, et plus souvent pour un certificat court, le serveur vérifie la date d'expiration de chaque certificat et signale dans son journal celui qui n'est pas renouvelé, quand il ne reste qu'un sixième de sa durée puis un trentième (15 jours puis 3 jours pour un certificat de 90 jours), avec la raison de l'échec.
- **Surveillance** : processeur, mémoire, disque et réseau du serveur et de chaque conteneur, en direct, avec la dernière heure ; reconnexion propre sur une connexion lente ou coupée.
- **Conteneurs** : la liste dans le dashboard ; consulter, démarrer, arrêter, redémarrer et suivre les journaux par l'API, en attendant les boutons du dashboard.
- **Mises à jour** : une nouvelle version est annoncée dans le dashboard et s'installe en un clic, avec sauvegarde de la base et de la configuration, contrôle de santé et retour automatique à la version précédente en cas d'échec ; `install.sh --restore` remet une sauvegarde.
- **Équipe** : inviter un membre depuis le dashboard, avec son rôle ; il choisit lui-même son mot de passe par un lien valable 7 jours, envoyé par e-mail ou transmis par l'administrateur. Un compte se suspend (ses sessions et jetons sont fermés aussitôt), se réactive ou se supprime ; ses sessions se ferment aussi sans le suspendre, en cas d'appareil perdu. Une adresse mal saisie se corrige : chacun change la sienne depuis « Mon compte », un administrateur celle d'un autre compte.
- **Comptes et sécurité** : rôles administrateur et membre, droits vérifiés à chaque appel, tentatives de connexion limitées, journal d'audit.
- **API** : contrat gRPC ([`api/proto`](api/proto)), servi aussi en Connect et gRPC-Web, avec des clients générés en TypeScript et en Dart.

**Pas encore là** : retour arrière d'un déploiement, déploiement depuis Git, assistant IA local, sauvegardes des applications, migration depuis les autres PaaS, client d'API à distance (`forgenet-cli`), droits par projet, et l'application mobile, dont seul le client d'API généré existe. Le détail, case par case, est dans la [matrice fonctionnelle](docs/ForgeNet_Matrice_Fonctionnelle_Complete_Dev.md) ; les choix d'architecture dans [`docs/decisions/`](docs/decisions/).

---

## Le problème

Vos données de production — logs, métriques, secrets, bases — finissent chez AWS, GCP ou Azure. Vos factures sont en dollars, votre support est à 5 000 km et 6 heures de décalage, et le moindre outil de diagnostic « intelligent » envoie vos logs à une API tierce.

**ForgeNet part de l'hypothèse inverse : rien ne sort de vos serveurs.** Pas les données, pas les logs, pas les prompts de l'assistant IA. Installable sur un VPS, un serveur nu ou une machine de bureau.

## 🧭 Où va ForgeNet

> Cette section décrit **la cible**, pas l'existant : ce que ForgeNet fait déjà est dans l'[État du projet](#-état-du-projet). La version 1.0 avance par [jalons](https://github.com/forgelab-dev/lfa-forgenet/milestones), et ses [critères de sortie](https://github.com/forgelab-dev/lfa-forgenet/issues/215) sont publics.

### Pour la 1.0

- **Sauvegardes et restauration** — les applications et leurs bases sauvegardées sur le serveur ou vers un stockage S3 (RustFS ou externe), programmées, et une restauration testée automatiquement. Aucun stockage cloud imposé.
- **Alertes** — être prévenu par e-mail, Discord, Slack, Telegram ou webhook quand un service tombe ou que le disque se remplit.
- **Retour arrière** — revenir à la version précédente d'une application en un clic, et automatiquement quand un déploiement échoue à son contrôle de santé.
- **Déploiement depuis GitHub** — construire l'image depuis un Dockerfile et déployer chaque push de la branche choisie, même sur un serveur sans domaine.
- **Sécurité prouvée** — chaque méthode de l'API classée et testée, rotation de la clé des secrets, mises à jour éprouvées par un test de panne, modèle de menace écrit.

### Plus tard

| | |
| --- | --- |
| 🧠 **IA d'administration 100 % locale** | Un assistant propulsé par [Ollama](https://ollama.com) qui analysera vos journaux, auditera votre sécurité et proposera un dimensionnement, **sans appel à une API externe**. Il sera optionnel et désactivé par défaut, pour ne pas peser sur les petits serveurs. |
| 📶 **Conçu pour le bas débit** | Mode dégradé avec file d'attente locale, rejeu automatique au retour du réseau, synchronisation différentielle et flux compressés. Pensé pour une connectivité réelle, pas pour un datacenter européen. |
| 📱 **App mobile native (Flutter)** | Surveillance en direct, terminal, alertes push et redémarrage d'urgence, avec confirmation biométrique. Le cas « incident à 2 h du matin », traité sérieusement. |
| 🔄 **Migration depuis vos outils actuels** | Import de vos projets Coolify, CapRover, Dokploy et Portainer. |
| 🚦 **Déploiements avancés** | Blue-Green et Canary, GitLab et Gitea, détection de buildpacks sans Dockerfile. |
| 🌍 **Souveraineté et facturation locales** | Résidence des données en zone CEDEAO/OHADA, facturation en FCFA (Mobile Money, carte) pour l'offre hébergée, support en français. |

> La liste exhaustive — 150+ fonctionnalités réparties sur 5 modules — est dans la **[matrice fonctionnelle](docs/ForgeNet_Matrice_Fonctionnelle_Complete_Dev.md)**.

## 🚀 Installation

Sur un serveur Debian ou Ubuntu, en root :

<!-- x-release-please-start-version -->
```bash
curl -fsSLO https://raw.githubusercontent.com/forgelab-dev/lfa-forgenet/v0.18.0/deploy/install.sh
less install.sh   # relisez un script avant de le lancer en root
sudo bash install.sh --domain forgenet.exemple.org --email vous@exemple.org
```
<!-- x-release-please-end -->

Le script vient du tag de la version : il installe l'image de cette même version, `ghcr.io/forgelab-dev/forgenet-server`, signée par cosign. Sa vérification est décrite dans [`docs/RELEASING.md`](docs/RELEASING.md#vérifier-une-image-publiée).

Le script installe Docker s'il manque (dépôt officiel, clé vérifiée), écrit `/opt/forgenet`, démarre le serveur et Caddy, puis crée le premier administrateur. Lancé sans terminal (cloud-init par exemple), il ne tire plus de mot de passe : l'administrateur choisit le sien par un lien de première connexion, valable 24 heures et une seule fois, envoyé à `--admin-email` si un relais SMTP est réglé, sinon écrit dans `/opt/forgenet/premier-acces`, lisible par root seul (`sudo cat /opt/forgenet/premier-acces`). Le lien n'est jamais affiché, puisque la sortie part dans le journal de cloud-init ; `sudo forgenet user login-link --username NOM` en refait un. Une installation antérieure garde son fichier `admin-password` s'il existe encore. Un mot de passe perdu se remplace sur le serveur par `forgenet user set-password --username NOM`. Le script se relance sans risque, par exemple pour ajouter un domaine ou changer de version (`bash install.sh --help`). Il installe aussi la commande d'administration `forgenet`, décrite plus bas.

**Sans domaine**, le dashboard n'écoute que sur le serveur : ouvrez-le par un tunnel SSH, `ssh -N -L 8080:127.0.0.1:8080 utilisateur@serveur`, puis `http://localhost:8080`. Les raisons de ce choix sont dans l'[ADR-0009](docs/decisions/0009-service-du-dashboard-en-production.md).

**E-mails** — facultatifs : sans relais, ForgeNet marche entièrement. Pour qu'il envoie ses messages, donnez-lui le relais SMTP de votre fournisseur de messagerie : `sudo bash install.sh --smtp-host smtp.exemple.org --smtp-user forgenet@exemple.org`. Le mot de passe du relais est demandé sur le terminal (ou lu dans `FORGENET_SMTP_PASSWORD` sans terminal), jamais passé en argument. Port 587 avec STARTTLS exigé par défaut, `--smtp-port 465` pour le TLS direct, `--smtp-from` pour un autre expéditeur, `--smtp-host ""` pour couper l'envoi. Le relais se règle aussi depuis la page **Réglages** du dashboard, sans connexion SSH ni redémarrage : les nouveaux réglages ne s'appliquent qu'après un e-mail d'essai accepté par le relais, le mot de passe y est gardé chiffré et jamais réaffiché, et l'envoi peut y être coupé. La dernière action l'emporte : relancer `install.sh --smtp-host` remplace les réglages faits depuis la page ([ADR-0015](docs/decisions/0015-relais-smtp-regle-depuis-le-dashboard.md)). Avec un relais, l'écran de connexion propose « Mot de passe oublié ? » : un lien valable une heure part à l'adresse du compte, avec la même réponse qu'un compte corresponde ou non, et au plus 5 demandes par heure pour un compte. Les invitations de la page **Équipe** partent aussi par e-mail ; sans relais, le dashboard montre le lien une seule fois à l'administrateur, qui le transmet. Chaque e-mail part en deux versions : le texte brut, et une version HTML aux couleurs de ForgeNet, avec un bouton pour le lien, sans image distante ni pixel de suivi ([ADR-0016](docs/decisions/0016-e-mails-en-deux-versions.md)). Le fonctionnement est décrit dans l'[ADR-0014](docs/decisions/0014-envoi-d-e-mails-et-liens-a-usage-unique.md).

**Statistiques d'usage** — facultatives, et désactivées tant que vous ne dites pas oui. `install.sh` pose la question, avec « non » par défaut ; `--telemetry on` ou `--telemetry off` répond d'avance, et la page **Réglages** change le choix à tout moment. Si vous acceptez, votre serveur envoie une fois par jour quatre valeurs : le numéro de format, un identifiant tiré au hasard, la version de ForgeNet et l'architecture. Ni domaine, ni adresse IP enregistrée, ni nom, ni contenu. Désactiver arrête l'envoi aussitôt et demande l'effacement de l'identifiant. Le code qui reçoit ces messages est dans [`deploy/telemetrie/`](deploy/telemetrie/README.md), et la décision dans l'[ADR-0017](docs/decisions/0017-telemetrie-opt-in.md).

**Mise à jour** — une nouvelle version est annoncée aux administrateurs en haut du dashboard, et « Mettre à jour » l'installe. En terminal, `sudo forgenet update` fait la même chose : sauvegarde de la base et de la configuration dans `/opt/forgenet/sauvegardes/`, bascule sur l'image signée de la release, contrôle de santé, et retour automatique à la version précédente en cas d'échec. Une version plus ancienne que celle en place est refusée. Le fonctionnement est décrit dans l'[ADR-0011](docs/decisions/0011-mise-a-jour-depuis-le-dashboard.md). Depuis une 0.1.x, qui ne sait pas encore se mettre à jour elle-même, le script fait la même sauvegarde puis réinstalle, sans retour automatique : en cas de souci, revenez à la sauvegarde.

**Revenir à une sauvegarde** — `sudo forgenet backups` liste les sauvegardes, avec leur date et leur version, et `sudo forgenet restore 20261114-150834-0.1.1` remet la base, `.env` et les fichiers d'installation, donc la version d'alors, puis redémarre le serveur. Les sites déployés ne s'arrêtent pas.

**Changer la clé des secrets** — les secrets que ForgeNet garde en base (mot de passe du relais SMTP réglé depuis le dashboard, valeurs des installations du Marketplace) sont chiffrés par `FORGENET_SECRET_KEY`, dans `/opt/forgenet/.env`. Changez-la si quelqu'un a pu la lire : copie de `.env` ou d'une sauvegarde sortie du serveur, accès root donné puis retiré. Changer la clé ne reprend pas ce qui a déjà été lu : si la base a pu être copiée avec la clé, changez aussi les secrets eux-mêmes (mot de passe du relais chez son fournisseur, valeurs des installations). `sudo forgenet secrets rotate` sauvegarde la base et `.env`, écrit une nouvelle clé, rechiffre tous les secrets d'un bloc, puis retire l'ancienne ; le serveur s'arrête quelques secondes, les sites déployés non. Interrompue, la rotation ne rend aucun secret illisible : le serveur lit avec les deux clés tant qu'elle n'est pas finie, et la même commande la reprend. Une sauvegarde faite **avant** une rotation se restaure avec son propre `.env`, qui porte la clé d'alors : `sudo forgenet restore` remet les deux ensemble. **Clé perdue** (`.env` effacé, sans sauvegarde) : les secrets chiffrés ne s'ouvrent plus, personne ne peut les rouvrir, nous compris. ForgeNet tire une nouvelle clé à la prochaine mise à jour ou relance d'`install.sh` ; ressaisissez alors le mot de passe du relais dans **Réglages**. Les applications du Marketplace continuent de tourner, mais pour les redéployer il faut les réinstaller en redonnant leurs valeurs ([#209](https://github.com/forgelab-dev/lfa-forgenet/issues/209)).

**Redémarrage du serveur** — ForgeNet et Caddy repartent seuls. Depuis la 0.4.1, les applications aussi : chaque service qui ne précise pas `restart:` est déployé avec `restart: unless-stopped` ([#70](https://github.com/forgelab-dev/lfa-forgenet/issues/70)). Une valeur écrite dans le fichier est respectée (`no` compris), une tâche ponctuelle qu'un autre service attend par `service_completed_successfully` n'est jamais relancée, et un service arrêté depuis le dashboard reste arrêté. Le fichier enregistré et affiché reste le vôtre. Une application déployée avant la 0.4.1 reçoit la politique à son prochain déploiement : après la mise à jour, redéployez-la une fois depuis le formulaire avec le même fichier. Le fonctionnement est décrit dans l'[ADR-0012](docs/decisions/0012-relance-des-applications-apres-un-redemarrage.md).

**Administration en terminal** — depuis la 0.5.0, `install.sh` installe la commande `forgenet` dans `/usr/local/bin` ([#71](https://github.com/forgelab-dev/lfa-forgenet/issues/71)) : plus besoin de `docker exec` ni de `docker compose -f /opt/forgenet/…`.

| Commande | Effet |
| --- | --- |
| `forgenet version` | version du serveur (révision, date de compilation) et de la commande |
| `forgenet status` | état du serveur et de Caddy, santé, dernière mise à jour, applications ; code de sortie 1 si le serveur n'est pas sain |
| `forgenet logs [-f] [-n N] [caddy\|maj]` | journaux du serveur, de Caddy ou de la dernière mise à jour |
| `forgenet update check` | dernière version publiée, comparée à celle en place |
| `sudo forgenet update [--version X.Y.Z]` | mise à jour, avec sauvegarde et retour arrière automatique |
| `sudo forgenet backups` · `sudo forgenet restore SAUVEGARDE` | lister les sauvegardes, revenir à l'une d'elles |
| `sudo forgenet secrets rotate` | changer la clé qui chiffre les secrets en base, sans les perdre |
| `forgenet user create --username NOM --email ADRESSE` | créer un compte (mot de passe demandé) |
| `forgenet user set-password --username NOM` | remplacer un mot de passe perdu ; ferme les sessions du compte |
| `forgenet user set-email --username NOM --email ADRESSE` | corriger l'adresse d'un compte ; ses liens en attente sont annulés, un avis part à l'ancienne adresse si un relais SMTP est réglé |
| `forgenet user login-link --username NOM [--send]` | refaire un lien de première connexion (24 heures, usage unique) : affiché, ou envoyé à l'adresse du compte avec `--send` |
| `forgenet user suspend\|resume --username NOM` | suspendre un compte (sessions, jetons et liens fermés) ou le réactiver |
| `forgenet user delete --username NOM` | supprimer un compte, après avoir retapé son nom ; le journal d'audit garde ses entrées |

`forgenet help` donne le détail. Les commandes marquées `sudo` demandent root, les autres marchent aussi pour un membre du groupe `docker`. Une mise à jour faite depuis le dashboard ne touche pas à la commande : `forgenet version` le signale, et `sudo forgenet update` la remet à niveau. Sur une installation antérieure à la 0.5.0, lancez une fois le `install.sh` de la nouvelle version (`sudo bash install.sh`), qui l'ajoute. À ne pas confondre avec `forgenet-cli`, le client d'API à distance prévu pour les scripts et la CI. Le choix est expliqué dans l'[ADR-0013](docs/decisions/0013-commande-forgenet-sur-le-serveur.md).

**Désinstaller** — `sudo docker compose --project-directory /opt/forgenet down` arrête le serveur et Caddy ; les applications déployées, chacune dans sa pile `forgenet-<projet>`, se suppriment avant depuis le dashboard. Retirez ensuite la commande et le dossier : `sudo rm /usr/local/bin/forgenet` et `sudo rm -r /opt/forgenet` (ses sauvegardes partent avec lui : copiez-les avant si besoin). La base et les certificats restent dans les volumes Docker `forgenet_forgenet-data`, `forgenet_caddy-data`, `forgenet_caddy-config` et `forgenet_caddy-admin`, jusqu'à leur suppression par `docker volume rm`.

**Prérequis** — Debian ou Ubuntu, x86_64 ou ARM64, 2 Go de RAM, ports 80 et 443 libres.

<details>
<summary>Installation manuelle avec Docker Compose</summary>

```bash
git clone https://github.com/forgelab-dev/lfa-forgenet.git
cd lfa-forgenet/deploy
cp .env.example .env && chmod 600 .env   # puis remplissez-le
docker compose up -d
sudo install -m 0755 forgenet /usr/local/bin/forgenet   # commande d'administration
forgenet user create --username admin --email vous@exemple.org
```

</details>

## 🤔 Pourquoi pas Coolify ou Dokploy ?

Ce sont d'excellents outils, matures et gratuits, et ils font aujourd'hui plus que ForgeNet : déploiement depuis Git, retour arrière, sauvegardes planifiées, des centaines d'applications en un clic. S'il vous faut tout cela maintenant, choisissez-les.

ForgeNet est plus jeune et vise autre chose : une administration en français, une IA qui reste sur votre serveur, et un outil qui supporte une mauvaise connexion. Voici où nous en sommes :

| | ForgeNet v0.17.0 |
| --- | :---: |
| Self-hosted gratuit, sans limite | ✅ |
| HTTPS automatique | ✅ |
| Support en français | ✅ |
| IA d'administration 100 % locale | prévu |
| App mobile native | prévu |
| Mode dégradé / bas débit | prévu |
| Import depuis les autres PaaS | prévu |
| Facturation FCFA / Mobile Money | prévu |
| Blue-Green / Canary | prévu |

Comparaison faite le 21 décembre 2026 avec ForgeNet v0.17.0, à partir des README de [Coolify](https://github.com/coollabsio/coolify) et de [Dokploy](https://github.com/Dokploy/dokploy).

## 🏗 Architecture

| Composant | Stack | Rôle |
| --- | --- | --- |
| **Core Engine** | Go, gRPC, Connect | Orchestration Docker, métriques (`gopsutil`), pilotage Caddy, appels IA |
| **Dashboard Web** | React, Vite, Tailwind | Administration complète : marketplace, logs, domaines, bases |
| **App Mobile** | Flutter | Supervision temps réel, alerting push, gestion de crise |
| **Moteur IA** | Ollama (Llama 3, Mistral, CodeLlama) | Analyse de logs, audit sécurité, assistance — en local |
| **Reverse Proxy** | Caddy | Routage, TLS automatique, load balancing |

<details>
<summary>Structure du dépôt (monorepo)</summary>

```
├── api/          # Contrats gRPC + OpenAPI — source de vérité, codegen Go/TS/Dart
├── cmd/          # Binaires : forgenet-server, forgenet-agent, forgenet-cli
├── internal/     # Cœur métier Go (orchestrator, proxy, metrics, ai, auth…)
├── pkg/          # SDK Go public
├── web/          # Dashboard React + Vite
├── mobile/       # Application Flutter
├── templates/    # Catalogue Marketplace 1-click
├── deploy/       # install.sh, docker-compose, Caddyfile
└── docs/         # Spécification, matrice fonctionnelle, ADRs
```

</details>

## 🧑‍💻 Contribuer

Les contributions sont bienvenues — code, templates de marketplace, traductions, documentation ou simple retour d'usage.

```bash
git clone https://github.com/forgelab-dev/lfa-forgenet.git
cd lfa-forgenet
task setup     # dépendances Go, Node et Flutter
task dev       # stack complète en local
task test      # suite de tests
```

**Conventions** — [Conventional Commits](https://www.conventionalcommits.org) (`feat:`, `fix:`, `chore:`), SemVer sur le Core Engine, revue par Pull Request obligatoire avant merge sur `main`. Consultez [CONTRIBUTING.md](CONTRIBUTING.md) avant votre première PR.

Vous cherchez par où commencer ? Les issues étiquetées [`good first issue`](https://github.com/forgelab-dev/lfa-forgenet/labels/good%20first%20issue) sont faites pour ça : annoncez-vous d'abord en commentaire, comme l'explique [CONTRIBUTING.md](CONTRIBUTING.md#manières-de-contribuer).

## 📦 Éditions

ForgeNet suit un modèle **open-core** : le cœur du produit est gratuit et le restera.

| Édition | Contenu | Prix |
| --- | --- | --- |
| **Community** | Déploiement, monitoring, reverse proxy, IA locale, backups — sans limite de conteneurs ni de serveurs | Gratuit, Apache 2.0 |
| **Enterprise** | SSO/SAML, multi-tenant & marque blanche, HA, rotation de secrets, export de conformité | Sur devis |
| **Managed Cloud** | ForgeNet hébergé et opéré par LucidForge Africa, facturé en FCFA | À partir de ~5 000 FCFA/mois |

Ce tableau décrit la cible : ce qui existe déjà est dans l'[État du projet](#-état-du-projet).

Aucune fonctionnalité Community n'est retirée ou bridée pour pousser vers une édition payante.

## ❤️ Soutenir le projet

ForgeNet est développé en Afrique de l'Ouest avec des moyens modestes. Si le projet vous est utile :

- ⭐ **Mettez une étoile** — c'est gratuit et c'est ce qui nous rend visibles
- 💜 **[GitHub Sponsors](https://github.com/sponsors/forgelab-dev)** — soutien mensuel ou ponctuel, 0 % de frais de plateforme
- 📱 **[Faire un don](https://don.lucidforgeafrica.com/forgenet)** — Mobile Money ou carte en FCFA (FedaPay, KkiaPay), ou PayPal en dollars depuis l'international
- 🗣 **Parlez-en** — un article, un tweet, une démo à votre équipe

## 📄 Licence

[Apache 2.0](LICENSE) — © [LucidForge Africa](https://lucidforgeafrica.com)

<div align="center">
<sub>Construit en Afrique de l'Ouest 🌍 — parce que la souveraineté numérique ne devrait pas être un produit d'importation.</sub>
</div>
