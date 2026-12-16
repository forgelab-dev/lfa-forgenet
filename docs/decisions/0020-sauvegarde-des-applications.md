# ADR-0020 : sauvegarde et restauration des applications

- Statut : proposé
- Date : 2026-12-16
- Contexte : ticket #172, première étape de #167 ; s'appuie sur les ADR-0003
  (stacks Compose), 0011 (conteneur de mise à jour), 0015 (secrets chiffrés en
  base), 0018 et 0019 (templates et leurs valeurs)

## Contexte

ForgeNet sauvegarde sa propre base et son `.env` avant chaque mise à jour, sur
le même disque (ADR-0011). Les applications n'ont rien. Avant d'écrire du code,
il faut répondre à quatre questions : comment copier les données d'une
application en marche, qui a le droit de les lire, sous quelle forme les
garder, et comment les rouvrir quand le serveur est perdu.

ForgeNet vise de petits serveurs et des connexions lentes ou coupées : une
sauvegarde ne doit ni saturer la mémoire, ni renvoyer chaque nuit des données
qui n'ont pas changé.

## Décision

### Les données : une copie des volumes, application figée

La même méthode sert pour toutes les applications, templates comme stacks
déployées à la main :

1. **Premier passage**, application en marche : il copie l'essentiel.
2. **Application figée** par `docker pause` : ses processus s'arrêtent net,
   sans être fermés.
3. **Second passage** : il ne relit que les fichiers modifiés depuis le premier.
4. **Reprise** (`docker unpause`). Le premier passage est oublié.

La copie est celle d'un instant précis, comme après une coupure de courant.
PostgreSQL, MySQL et SQLite sont conçus pour repartir de cet état. Le manifeste
des templates (ADR-0018) ne change pas.

- **Une application ne doit jamais rester figée.** ForgeNet note en base ce
  qu'il va figer avant de le faire, et le libère à son démarrage s'il a été
  interrompu. La pause a une durée maximale : au-delà, l'application repart et
  la sauvegarde est en échec.
- Dans une stack à plusieurs services, ils sont figés l'un après l'autre, ceux
  qui dépendent d'une base avant elle.
- Seuls les **volumes nommés** sont sauvegardés. Un montage d'un dossier de
  l'hôte ne l'est pas, et le dashboard le dit.

### L'accès : un conteneur jetable, sans le socket Docker

Le serveur n'a toujours accès à aucun volume d'application. Pour chaque
opération, il lance un conteneur à partir de sa propre image, comme pour une
mise à jour (ADR-0011), avec moins de droits :

- les volumes de cette application seulement, en lecture seule pour une
  sauvegarde ;
- aucune capacité sauf `DAC_READ_SEARCH` pour lire, ou `CHOWN`, `DAC_OVERRIDE`
  et `FOWNER` pour restaurer ;
- pas de socket Docker, et pas de réseau sauf pour un envoi vers S3 ;
- la clé du dépôt arrive par l'entrée standard, pas par l'environnement, que
  `docker inspect` affiche.

### Le format : un dépôt restic

[restic](https://restic.net) (licence BSD-2-Clause, maintenu, version 0.20.0)
est ajouté à l'image de ForgeNet, épinglé par version et par empreinte. Il
apporte ce qu'il faudrait sinon écrire : chiffrement, sommes de contrôle,
compression, envoi des seules différences, rétention et stockage S3. C'est un
programme à part, appelé comme `docker compose` (ADR-0003) : aucune dépendance
Go de plus.

- **Un dépôt par serveur**, dans `/opt/forgenet/sauvegardes/applications/`.
- **Toujours le disque local d'abord**, puis `restic copy` vers S3. Écrire
  directement vers S3 laisserait l'application figée le temps de l'envoi.
- **Pas de limite stricte de mémoire** sur le conteneur : restic est réglé pour
  rester petit (`GOMAXPROCS=2`, une lecture à la fois). Ses fichiers temporaires
  vont sur le disque, pas en mémoire. Voir les essais.

### Le contenu d'une sauvegarde

- Les volumes nommés.
- Une fiche : fichier Compose, empreinte exacte des images, variables, domaines
  et liaisons.

Les variables y sont lisibles, mais le dépôt entier est chiffré et elles ne sont
jamais écrites ailleurs. Gardées sous `FORGENET_SECRET_KEY`, elles ne
s'ouvriraient plus sur un serveur neuf.

**ForgeNet entre dans le même dépôt** : une copie de sa base (`VACUUM INTO`) et
son `.env`. La sauvegarde faite avant chaque mise à jour reste en place : elle
sert au retour arrière automatique.

### La clé : une pour le serveur, une pour l'administrateur

Un dépôt restic accepte plusieurs clés qui ouvrent les mêmes données.

- **La clé du serveur**, tirée au hasard, est gardée en base, chiffrée par
  `FORGENET_SECRET_KEY` (ADR-0015). Elle permet de sauvegarder, de restaurer et
  de tester une restauration (#177) sans rien demander.
- **La clé de secours** est montrée une seule fois, avec la consigne de la garder
  hors du serveur. ForgeNet n'en garde pas de copie. L'administrateur en retape
  une partie avant que les sauvegardes soient activées. S'il la perd et que le
  serveur marche encore, il en crée une autre et l'ancienne est retirée.

Serveur perdu : sur un ForgeNet neuf, l'adresse S3, ses identifiants et la clé
de secours suffisent. **Serveur et clé de secours perdus : les données le sont
aussi, et personne ne peut les rouvrir, nous compris.** Le dashboard le dit en
ces termes.

## Essais du 2026-12-16

Sur un poste de développement (8 cœurs, disque SSD, amd64), avec les images
exactes des templates et des écritures pendant toute la sauvegarde. Chaque
écriture confirmée était notée hors de l'application, pour la rechercher ensuite.

| Application | Pause | Contrôle après restauration |
|---|---|---|
| PostgreSQL 18.7, 881 Mio, 8 clients `pgbench` | 2,6 s | les soldes concordent, `pg_amcheck` sain, la dernière ligne confirmée avant la pause est là |
| Gitea 28.4.0 (SQLite et Git), 2 Mio | 2,0 s | `integrity_check` et `git fsck` sains, tickets et fichiers confirmés présents |

- **Les différences seules** : les 881 Mio de PostgreSQL ont pris 47 Mio dans le
  dépôt la première fois, compressés, puis 7 à 11 Mio par passage. Les données de
  `pgbench` se compressent très bien ; de vraies données prendront plus de place.
- **`pg_dump`**, pour comparer : 4,7 s sans aucune pause, restauration saine.
- **La copie à chaud, sans pause**, s'est restaurée sans erreur à cet essai. Elle
  est quand même écartée : PostgreSQL ne garantit rien dans ce cas, et un essai
  réussi ne prouve pas le suivant.
- **Mémoire** : 370 Mio avec les réglages par défaut, environ 115 Mio avec ceux
  retenus.
- **Une limite stricte tue la restauration** : avec 256 Mio, et parfois 512, le
  noyau a arrêté restic. Il n'en utilisait que 65 ; le reste était des écritures
  en attente vers le disque, que Docker compte aussi. Sans limite, cinq
  restaurations sur cinq ont réussi.
- **Dossier temporaire** : 64 Mio en mémoire ne suffisent pas pour un envoi S3,
  qui échoue.
- **Réseau coupé 40 s** pendant un envoi vers RustFS : l'envoi attend et se
  termine, dépôt sain. restic réessaie pendant 15 minutes.
- **Envoi arrêté** (conteneur stoppé ou tué) après 12 s : aucune sauvegarde
  incomplète n'apparaît, mais tout est renvoyé à la reprise. restic n'inscrit ce
  qu'il a envoyé qu'au plus toutes les 10 minutes : un arrêt peut donc coûter
  jusqu'à 10 minutes d'envoi.
- **Un arrêt brutal laisse un verrou** dans le dépôt. ForgeNet, seul à y écrire,
  devra le retirer avant l'opération suivante.

**Pas encore essayé** : MySQL, Valkey, RustFS et Uptime Kuma, une base de
plusieurs Go, l'arm64 et un petit VPS. La durée de la pause dépend des fichiers
modifiés entre les deux passages : elle est à mesurer sur une grosse base avant
de livrer #173.

## Options écartées

- **Un export propre à chaque base** (`pg_dump`, `mysqldump`) comme méthode
  générale : aucune pause, et un fichier lisible par une autre version. Mais il
  faut une commande par logiciel, il ne couvre ni Gitea, ni Uptime Kuma, ni les
  stacks déployées à la main, et il oublie les fichiers rangés à côté de la base.
  Il pourra s'ajouter pour PostgreSQL et MySQL si la pause gêne sur de grosses
  bases.
- **Arrêter l'application** au lieu de la figer : l'état est plus propre, mais la
  coupure est plus longue et les connexions sont perdues.
- **Une archive `tar` chiffrée avec age** : très simple, mais chaque sauvegarde
  renverrait toutes les données, et la rétention, la reprise et les sommes de
  contrôle seraient à écrire.
- **kopia** : proche de restic, avec une interface et un serveur dont ForgeNet n'a
  pas besoin. Une faille critique y a été publiée en mai 2026.
- **Monter les volumes dans le serveur** : il lirait en permanence les données de
  toutes les applications.
- **Chiffrer avec `FORGENET_SECRET_KEY` seule** : elle disparaît avec le serveur.

## Conséquences

- L'image de ForgeNet grossit : restic pèse environ 12 Mo compressé.
- Restaurer demande la même architecture de processeur que la sauvegarde pour les
  bases de données, et reprend exactement les mêmes images.
- Une application liée à une base figée attend pendant la pause. Au-delà de son
  propre délai d'attente, elle peut rendre une erreur.
- Il faut de la place sur le disque local, même quand une copie part vers S3.
- Le document de projet cite MinIO ; n'importe quel stockage S3 convient, dont
  RustFS du Marketplace.

Sous-issues à ajuster si cette décision est acceptée :

- **#173** : le premier écran crée la clé de secours ; « télécharger » devient un
  export, car une sauvegarde n'est plus un fichier unique.
- **#175** : la reprise d'un envoi est celle décrite plus haut, et restic remplace
  le choix d'un client S3.
- **#177** : la clé du serveur suffit, la clé de secours n'est jamais demandée.
