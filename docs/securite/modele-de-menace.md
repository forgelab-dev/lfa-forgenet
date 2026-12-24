# Modèle de menace de ForgeNet

Ce que ForgeNet protège, contre qui, comment, et ce qu'il ne protège pas. Ce document sert à l'administrateur qui
se demande s'il peut lui confier sa production, et à la personne qui relit une pull request : une modification qui
affaiblit une protection décrite ici doit le dire.

État au 24/12/2026 : version 0.17.0 et branche `main`. ForgeNet est encore en alpha : ce document dit aussi ce qui
manque, avec l'issue qui s'en charge quand elle existe. Une faille se signale en privé, comme le dit
[`SECURITY.md`](../../SECURITY.md), jamais dans une issue.

## Ce que ForgeNet protège

| Bien | Où il vit |
|---|---|
| L'accès au dashboard et à l'API : comptes, sessions, jetons d'API | base SQLite du serveur (volume `forgenet_data`) |
| Les secrets gardés en base : mot de passe du relais SMTP réglé depuis le dashboard, valeurs des installations du Marketplace | base, chiffrés par `FORGENET_SECRET_KEY` |
| Les clés du serveur : `FORGENET_SECRET_KEY` et le secret qui signe les sessions | `/opt/forgenet/.env` (root seul, mode 0600) |
| Le socket Docker, donc le serveur entier | monté dans le conteneur du serveur |
| Caddy : routes, certificats, API d'administration | conteneur `forgenet-caddy` |
| Les sauvegardes de ForgeNet (base et `.env`, avant chaque mise à jour) | `/opt/forgenet/sauvegardes/` (mode 0700) |
| Les mises à jour : ce qui est installé est bien ce qui a été publié | release GitHub, image `ghcr.io/forgelab-dev/forgenet-server` |

## Contre qui

1. **Un visiteur d'Internet**, sans compte : il voit les ports 80 et 443 de Caddy, et les applications publiées.
2. **Un membre de l'équipe**, ou quelqu'un qui a volé un compte membre.
3. **Un administrateur de ForgeNet**, ou quelqu'un qui a volé un compte administrateur.
4. **Une application déployée malveillante** : une image piégée, ou une application compromise par sa propre faille.
5. **Quelqu'un qui accède au disque** : copie d'une sauvegarde, disque récupéré chez l'hébergeur, fichier sorti du serveur.
6. **Quelqu'un qui falsifie une publication** : release ou image modifiée entre notre CI et le serveur.

## Ce que ForgeNet ne protège pas

- **Un accès root au serveur**, ou à son hébergeur : il voit tout, clés comprises.
- **Un administrateur de ForgeNet** : il déploie ce qu'il veut, donc il a le pouvoir de root sur le serveur (voir le
  socket Docker, plus bas). C'est voulu : ForgeNet est fait pour l'administrateur du serveur. Ne donnez ce rôle qu'à
  qui pourrait avoir root.
- **Une application qui laisse fuir ses propres données**, ou la faille d'une image tierce : ForgeNet l'isole, il ne
  la corrige pas.
- **Un serveur éteint ou coupé d'Internet** : il ne peut prévenir personne. Une surveillance placée ailleurs est
  nécessaire, par exemple Uptime Kuma sur une autre machine (#168).
- **Le déni de service volumétrique et l'ingénierie sociale**, comme le dit `SECURITY.md`.

## Le point le plus sensible : le socket Docker

ForgeNet pilote Docker : le conteneur du serveur reçoit le socket Docker, par le groupe du socket. Avoir ce socket,
c'est pouvoir lancer un conteneur privilégié qui monte tout le disque : **qui contrôle le serveur ForgeNet contrôle
la machine**. Tout le reste de ce document sert à ce que personne d'autre qu'un administrateur n'y parvienne.

Ce qui le limite aujourd'hui :

- **Le conteneur du serveur est fermé** ([`deploy/docker-compose.yml`](../../deploy/docker-compose.yml)) : utilisateur
  sans droits (10001), système de fichiers en lecture seule, aucune capacité Linux (`cap_drop: [ALL]`),
  `no-new-privileges`. Une faille dans le serveur ne donne pas directement root dans le conteneur ; elle donne le
  socket, d'où l'importance des points suivants.
- **Refus par défaut** : chaque méthode de l'API a un niveau (public, membre, administrateur), et une méthode sans
  niveau est réservée aux administrateurs ([`internal/auth/interceptor.go`](../../internal/auth/interceptor.go)). Un
  test oblige à classer chaque méthode nouvelle et vérifie chaque niveau sur les trois portes (#208).
- **Seuls les administrateurs déploient**, installent un template, changent un domaine ou agissent sur un conteneur.
- **Le serveur n'écoute qu'en local** : le port 8080 est publié sur `127.0.0.1` seulement. Sans domaine, on y
  accède par un tunnel SSH ([ADR-0009](../decisions/0009-service-du-dashboard-en-production.md)). Avec un domaine,
  seul Caddy est exposé, et le serveur n'est pas sur le réseau des applications.
- **Les fichiers Compose ne voient pas les variables du serveur** : `docker compose` reçoit un environnement réduit à
  `PATH`, `HOME` et `DOCKER_*`, et les préfixes `FORGENET_`, `DOCKER_` et `COMPOSE_` sont réservés
  ([`internal/orchestrator/compose/compose.go`](../../internal/orchestrator/compose/compose.go),
  [ADR-0003](../decisions/0003-stacks-compose-par-la-commande-docker-compose.md)) : un fichier ne peut pas lire une
  clé du serveur par `${FORGENET_…}`.
- **Les templates du Marketplace sont vérifiés par la CI** : `privileged`, `cap_add`, `network_mode`, `pid`, `ipc`,
  les ports publiés et les montages de l'hôte y sont refusés
  ([`internal/marketplace/composecheck.go`](../../internal/marketplace/composecheck.go),
  [ADR-0018](../decisions/0018-format-des-templates-marketplace.md)).
- **Les sauvegardes des applications passeront par un conteneur jetable sans le socket**, sans réseau, avec les seuls
  volumes de l'application en lecture seule ([ADR-0020](../decisions/0020-sauvegarde-des-applications.md), #191).

Ce qui ne le limite pas : un fichier Compose collé par un administrateur n'est pas filtré. Il peut monter le socket
ou demander `privileged`. C'est le pouvoir de l'administrateur, pas une faille ; le journal d'audit garde la trace
de chaque déploiement.

## Menaces et protections

### 1. Un visiteur d'Internet

| Menace | Protection | Où |
|---|---|---|
| Deviner un mot de passe | bcrypt ; au plus 10 échecs par 15 minutes, puis refus ; le refus ne dit pas si le compte existe | [`internal/auth/password.go`](../../internal/auth/password.go), [`internal/transport/grpc/auth_service.go`](../../internal/transport/grpc/auth_service.go) |
| Repérer les comptes par « mot de passe oublié » | même réponse qu'un compte existe ou non ; au plus 5 demandes par heure par compte, 20 par adresse | [`password_reset.go`](../../internal/transport/grpc/password_reset.go), [ADR-0014](../decisions/0014-envoi-d-e-mails-et-liens-a-usage-unique.md) |
| Réutiliser un lien d'accès | lien à usage unique, à durée courte ; seule son empreinte est gardée | [ADR-0014](../decisions/0014-envoi-d-e-mails-et-liens-a-usage-unique.md) |
| Appeler l'API sans compte | refus par défaut ; seules les sondes de santé et l'ouverture de session sont publiques | [`interceptor.go`](../../internal/auth/interceptor.go) |
| Écouter le trafic | HTTPS par Caddy et Let's Encrypt ; sans domaine, rien n'est exposé | [ADR-0007](../decisions/0007-forgenet-pilote-caddy.md), [ADR-0009](../decisions/0009-service-du-dashboard-en-production.md) |
| Injecter du script ou encadrer le dashboard | politique de contenu stricte (`script-src 'self'`, `frame-ancestors 'none'`), `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer` | [`internal/transport/http/dashboard.go`](../../internal/transport/http/dashboard.go) |
| Ouvrir un flux de mesures depuis un autre site | même origine exigée pour les WebSocket, jeton obligatoire | [`internal/transport/ws/metrics.go`](../../internal/transport/ws/metrics.go) |
| Piloter Caddy | son API d'administration n'est qu'un socket Unix en mode 0660, partagé avec le serveur, jamais un port | [ADR-0007](../decisions/0007-forgenet-pilote-caddy.md) |

Limite connue : le jeton de session est gardé dans le `sessionStorage` du navigateur ([`web/src/features/auth/storage.ts`](../../web/src/features/auth/storage.ts)). Il disparaît à la fermeture de l'onglet, mais un script injecté pourrait le lire ; la politique de contenu est la défense. Un cookie `HttpOnly` serait plus sûr : **pas encore**, l'[ADR-0006](../decisions/0006-le-navigateur-parle-a-l-api.md) a laissé les cookies hors du sujet.

### 2. Un membre, ou un compte membre volé

| Menace | Protection | Où |
|---|---|---|
| Agir sur le serveur (déployer, arrêter, changer un domaine, lire les réglages) | réservé aux administrateurs ; les membres consultent seulement | [`interceptor.go`](../../internal/auth/interceptor.go) (#208) |
| Garder l'accès après son départ | suspendre un compte ferme ses sessions, ses jetons et ses liens ; un jeton révoqué ou expiré est refusé partout | `TeamService`, [`internal/auth/service.go`](../../internal/auth/service.go) |
| Lire les journaux d'une application, qui peuvent contenir des données sensibles | **pas encore** : ils sont ouverts aux membres | #185 |

### 3. Un administrateur, ou un compte administrateur volé

Il a le pouvoir de root sur le serveur (voir plus haut). Ce qui en limite les dégâts :

| Menace | Protection | Où |
|---|---|---|
| Agir sans laisser de trace | les actions d'administration (déploiements, domaines, conteneurs, comptes, réglages, mises à jour) sont inscrites au journal d'audit, sans secret | [`internal/audit`](../../internal/audit/auditor.go) |
| Voler un compte administrateur par son seul mot de passe | **pas encore** : pas de second facteur | aucune issue (voir « Écarts » plus bas) |

### 4. Une application déployée malveillante

| Menace | Protection | Où |
|---|---|---|
| Lire les clés ou la base de ForgeNet | le serveur est sur son propre réseau, sans les applications ; ses variables ne passent pas aux fichiers Compose ; son volume de données n'est monté dans aucune application | [`deploy/docker-compose.yml`](../../deploy/docker-compose.yml), [`compose.go`](../../internal/orchestrator/compose/compose.go) |
| Joindre la base d'une autre application | chaque base du Marketplace a son réseau interne ; seuls les services reliés à elle le rejoignent | [`internal/servicenet`](../../internal/servicenet/servicenet.go), [ADR-0018](../decisions/0018-format-des-templates-marketplace.md) |
| Sortir de son conteneur | l'isolation de Docker ; les templates du Marketplace ne peuvent demander aucun privilège | [`composecheck.go`](../../internal/marketplace/composecheck.go) |
| Remplir le disque | **pas encore** : alerte de disque (#170), rotation des journaux de Docker vérifiée (#185) | #170, #185 |

### 5. Un accès au disque

| Menace | Protection | Où |
|---|---|---|
| Lire les secrets dans une copie de la base | chiffrés en AES-256-GCM par `FORGENET_SECRET_KEY`, liés à leur usage | [`internal/sealed/box.go`](../../internal/sealed/box.go), [ADR-0015](../decisions/0015-relais-smtp-regle-depuis-le-dashboard.md) |
| Lire la clé elle-même | `.env` en mode 0600, sauvegardes en 0700 ; la clé est sur le même disque que la base : le chiffrement protège une copie de la base seule, pas un disque entier | [`deploy/install.sh`](../../deploy/install.sh) |
| Continuer d'ouvrir les secrets avec une clé qui a fui | **en cours** : changer la clé sans perdre les secrets | #209 |
| Lire une sauvegarde d'application | **en cours** : dépôt restic chiffré, clé du serveur et clé de secours gardée hors du serveur | [ADR-0020](../decisions/0020-sauvegarde-des-applications.md), #167 |

### 6. Une publication falsifiée

| Menace | Protection | Où |
|---|---|---|
| Installer une image modifiée | le serveur lit la fiche de la release sur l'API GitHub en HTTPS et tire l'image par son **empreinte**, pas par une étiquette déplaçable ; les fichiers d'installation sont comparés à leur empreinte | [ADR-0011](../decisions/0011-mise-a-jour-depuis-le-dashboard.md), [`internal/update`](../../internal/update/release.go) |
| Publier une image non signée | la CI signe chaque image avec cosign, et la signature se vérifie par la commande de [`docs/RELEASING.md`](../RELEASING.md) ; **le serveur ne la vérifie pas encore lui-même** : il fait confiance à la fiche servie par GitHub | aucune issue (voir « Écarts ») |
| Embarquer une dépendance vulnérable | `govulncheck` bloque une pull request dont le code atteint une faille connue ; les alertes Dependabot du dépôt sont actives | [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml) |
| Casser le serveur par une mise à jour | sauvegarde avant, contrôle de santé après, retour automatique à la version d'avant en cas d'échec ; un test de panne avec un vrai Docker est **en cours** | [ADR-0011](../decisions/0011-mise-a-jour-depuis-le-dashboard.md), #210 |

Les statistiques d'usage ne partent que si un administrateur les active, et ne portent ni domaine, ni nom, ni contenu ([ADR-0017](../decisions/0017-telemetrie-opt-in.md)).

## Écarts à combler avant la 1.0

Ces manques ont été relevés en écrivant ce document, et ont chacun leur issue dans l'étape « Sécurité » (#207) :

- **Second facteur pour les comptes, obligatoire pour les administrateurs** (#227). Un compte administrateur volé,
  c'est le serveur.
- **Vérification de la signature cosign par le serveur** avant une mise à jour, au lieu de la seule confiance dans la
  fiche servie par GitHub (#228).
- **Jeton de session en cookie `HttpOnly`**, à rediscuter avec l'ADR-0006 (#229).
- **Accès au socket Docker par un intermédiaire** qui ne laisse passer que les appels dont ForgeNet a besoin, au lieu
  du socket entier (#230).

Ce document se tient à jour avec le code : une pull request qui ajoute, retire ou affaiblit une protection le
modifie dans la même pull request.

---

## English summary

ForgeNet protects access to its dashboard and API, the secrets it keeps encrypted in its database, its server keys,
the Docker socket (and therefore the whole host), Caddy, its own backups and its update channel. It does **not**
protect against root on the host, against a ForgeNet administrator (who can deploy anything, and so has root power by
design), against an application leaking its own data, or against a server that is down and cannot alert anyone.

The most sensitive point is the Docker socket: whoever controls the ForgeNet server controls the machine. It is
limited by a locked-down server container (non-root user, read-only filesystem, no Linux capabilities,
`no-new-privileges`), deny-by-default API access with a test that forces every method to be classified, deployments
reserved to administrators, the server listening on `127.0.0.1` only, Compose files that cannot read server
variables, and Marketplace templates that may not request any privilege.

Known gaps, each with its issue before 1.0: no second factor for administrators (#227), cosign signatures produced by
CI but not verified by the server itself (#228), the session token kept in `sessionStorage` rather than an `HttpOnly`
cookie (#229), and the full Docker socket rather than a filtering proxy (#230).
In progress: key rotation (#209), encrypted application backups (#167), a real-Docker failure test for updates (#210), log access rules (#185) and disk alerts (#170).
