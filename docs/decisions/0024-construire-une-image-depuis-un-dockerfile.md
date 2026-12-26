# ADR-0024 : construire une image depuis un Dockerfile

- Statut : proposé
- Date : 2026-12-24
- Contexte : issue #205, deuxième étape du cycle de déploiement (#203) et
  prérequis du déploiement depuis Git (#206) ; s'appuie sur les ADR-0003 (stacks
  Compose), 0004 (étapes d'un déploiement), 0015 (secrets chiffrés) et 0023
  (images notées pour le retour arrière)

## Contexte

ForgeNet ne lance que des images déjà publiées : pour déployer son propre code,
il faut construire et publier l'image ailleurs. L'étape `building` existe dans
le cycle d'un déploiement (ADR-0004), mais pour un fichier Compose elle ne fait
que le vérifier.

Construire sur le serveur, c'est exécuter le code de quelqu'un d'autre
(`RUN npm install`, un script de build) sur la machine qui fait tourner la
production. Trois exigences de #205 : ne jamais faire tomber ce qui tourne, ne
donner au build ni le socket Docker ni un secret du serveur, et borner la
mémoire, le processeur, la durée et la place.

## Essais du 2026-12-24

Sur Docker 29.10.2 et buildx 0.39.1 :

- **Un builder BuildKit à part** (`docker buildx create --driver
  docker-container`) reçoit bien les limites demandées : `--driver-opt
  memory=512m,cpu-quota=100000,cpu-period=100000` donne un conteneur limité à
  512 Mio et à un cœur.
- **Un build qui dépasse sa mémoire échoue proprement** : limite de 256 Mio, une
  étape qui en réclame 900 s'arrête sur « cannot allocate memory », et le
  builder reste en marche. Rien d'autre n'est touché.
- **Le conteneur du builder est privilégié**, sans socket Docker monté. C'est le
  réglage du pilote `docker-container`, et l'image « rootless » de BuildKit n'y
  change rien côté Docker : le processus tourne en utilisateur 1000, mais le
  conteneur garde `Privileged: true`. Les étapes `RUN` s'exécutent dans le bac à
  sable de BuildKit, sans privilège ; une évasion de ce bac à sable atteindrait
  pourtant un conteneur privilégié.
- Le premier démarrage d'un builder télécharge l'image de BuildKit (environ
  70 s sur ce poste).

## Décision

### Un builder BuildKit à part, borné

- ForgeNet crée et entretient **son propre builder**, `forgenet-builder`, et
  n'utilise jamais celui par défaut de Docker, qui n'a pas de limite.
- **Limites par défaut** : la moitié de la mémoire du serveur au plus 2 Gio, un
  cœur, **15 minutes** par build, **5 Gio** de cache. Réglables par
  l'administrateur. Un build arrêté par une limite échoue à l'étape `building`
  avec un message qui dit laquelle, et la version en place continue de tourner :
  rien n'est remplacé avant la fin du build (ADR-0004).
- **Le build ne voit que son contexte** : ni le socket Docker, ni l'environnement
  du serveur, ni ses volumes. Le réseau reste ouvert vers Internet, pour
  télécharger les dépendances.
- **Mais pas vers le serveur ni son voisinage** : un `RUN` pourrait sinon joindre
  l'adresse de métadonnées de l'hébergeur (`169.254.169.254`, qui donne parfois
  des identifiants), le réseau local du serveur et les applications déployées.
  Le builder tourne sur son propre réseau Docker, `forgenet-build`, et des règles
  de la chaîne `DOCKER-USER` refusent depuis ce réseau les adresses locales
  (`169.254.0.0/16`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, et leurs
  équivalents IPv6). Le coût est faible : quelques règles posées avec le
  builder, retirées avec lui.
- **Sauf le résolveur DNS de l'hôte** : chez certains hébergeurs, il a lui-même
  une adresse privée (`169.254.169.253` ou `10.0.0.2` chez AWS, par exemple), et
  le blocage casserait toute résolution de nom pendant le build. Une règle posée
  avant les refus laisse passer le port 53 (UDP et TCP) vers les seuls
  résolveurs que Docker donne au builder, lus au moment de poser les règles. On
  ne force pas un résolveur public : certains hébergeurs coupent le DNS sortant,
  et les noms internes d'un registre privé ne se résoudraient plus.
- **Les secrets de build** (jeton d'un registre privé, d'un dépôt de paquets)
  sont chiffrés en base comme les autres (ADR-0015) et passés par
  `--secret` de BuildKit, jamais par `--build-arg`, qui reste lisible dans
  l'historique de l'image. Ils n'apparaissent jamais dans le journal du build.

### D'où vient le code

- Un fichier Compose dont un service a `build:` avec un **contexte Git**
  (`https://…/depot.git#branche`) : BuildKit va le chercher lui-même. C'est le
  cas de cette étape, pour un dépôt public.
- Le dépôt connecté et cloné par ForgeNet, avec ses accès (#206), dans l'étape
  suivante.
- Un contexte local (`build: ./app`) n'a pas de sens pour un fichier collé dans
  le dashboard : il est refusé avec un message qui dit quoi faire.

### Pendant et après le build

- **Le journal du build** (`--progress=plain`) s'affiche en direct à l'étape
  `building` du suivi, comme le reste du déploiement (ADR-0004).
- **L'image construite** porte l'étiquette `forgenet/<application>/<service>:<identifiant
  du déploiement>` et le label `forgenet.deployment`. Son identifiant est noté
  avec les autres images du déploiement, pour le retour arrière (ADR-0023).
- **Le cache** sert d'un déploiement à l'autre. Sa place est visible et se
  libère depuis le dashboard, et BuildKit l'élague seul au-delà de la limite.

### Point ouvert : un builder sans privilège

Le conteneur privilégié du pilote `docker-container` est le point faible de
cette décision. Avant de livrer, essayer **BuildKit sans privilège, lancé par
ForgeNet lui-même** (image `moby/buildkit:rootless`, sans `--privileged`, avec
les options de sécurité que BuildKit documente pour ce mode) et piloté par le
pilote `remote` de buildx. S'il marche avec les mêmes limites, il remplace le
pilote `docker-container`. Sinon, la documentation et le modèle de menace le
disent : construire, c'est faire confiance au code qu'on construit, comme on
fait confiance à une image qu'on déploie.

## Options écartées

- **Le builder par défaut de Docker** (`docker compose build`) : aucune limite de
  mémoire ni de processeur avec BuildKit, et un build gourmand peut affamer les
  applications en place sur un petit serveur.
- **Kaniko** : construit sans démon, mais lui aussi dans un conteneur à qui il
  faut des droits étendus, et sans le cache partagé de BuildKit.
- **Construire hors du serveur** (CI de l'utilisateur, registre) : c'est déjà
  possible aujourd'hui avec une image publiée ; #205 répond au besoin de ceux
  qui n'ont ni l'un ni l'autre.
- **Passer les secrets en `--build-arg`** : ils restent dans l'historique de
  l'image.

## Conséquences

- Un conteneur `forgenet-builder` de plus, créé au premier build et rangé parmi
  ceux de ForgeNet (`forgenet.system`).
- L'image de BuildKit est épinglée par empreinte, comme les autres images que
  ForgeNet lance.
- Le modèle de menace gagne une ligne : le builder, ses limites, et son
  privilège tant que le point ouvert n'est pas réglé.
- Les réglages (limites, cache, secrets de build) entrent au contrat, à classer
  dans le tableau des accès (#208).

## À mesurer avant de livrer

- Durée et mémoire d'un build Node et d'un build Go sur un VPS de 2 Go (#205).
- Un build qui dépasse chaque limite (mémoire, durée, place) pendant qu'une
  application tourne : elle répond tout du long.
- Le builder sans privilège du point ouvert.
- Depuis un `RUN` : `169.254.169.254`, l'adresse du serveur sur son réseau local
  et une application déployée sont injoignables, un registre de paquets public
  répond.
- Sur un hôte dont le résolveur a une adresse privée (`10.0.0.2`, par exemple) :
  un `RUN` résout un nom public, et ne joint toujours rien d'autre sur cette
  adresse que le port 53.
