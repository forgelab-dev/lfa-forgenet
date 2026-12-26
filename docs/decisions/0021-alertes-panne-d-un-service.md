# ADR-0021 : alertes, détecter la panne d'un service et prévenir

- Statut : proposé
- Date : 2026-12-24
- Contexte : issue #169, première étape de #168 (alertes) ; s'appuie sur les
  ADR-0003 (stacks Compose), 0010 (relevé de fond des mesures) et 0014 (envoi
  d'e-mails)

## Contexte

L'écran Surveillance montre l'état du serveur à condition de le regarder. Rien
ne prévient l'administrateur quand un service s'arrête la nuit. Trois manques
dans le code actuel :

- le relevé de fond des mesures (ADR-0010) ne suit que les conteneurs en marche :
  un conteneur arrêté disparaît du direct, sans laisser d'événement ;
- le contrat connaît l'état d'un conteneur (`running`, `exited`…), pas le
  résultat de sa sonde de santé ;
- la file d'envoi des e-mails (`mail.Outbox`, trois essais) vit en mémoire : un
  message en attente est perdu si le serveur redémarre.

Cette étape pose le socle que réutiliseront l'alerte de disque (#170) et les
autres canaux (#171). Avant le code, il faut décider comment la panne est vue,
quand une alerte s'ouvre et se ferme, et combien de temps on garde l'historique.

## Essai du 2026-12-24

Sur un Docker 29 de poste de développement, `docker events` filtré sur des
conteneurs d'essai :

| Ce qui arrive | Événements reçus, dans l'ordre |
|---|---|
| `docker stop` (arrêt demandé) | `kill`, `stop`, `die` (code 0) |
| `docker kill`, `docker rm -f` | `kill`, `die` (code 137) — pas de `stop` |
| le processus s'arrête seul en erreur | `die` (code 3) seul |
| manque de mémoire | `oom`, puis `die` (code 137) |
| sonde de santé en échec | `health_status: unhealthy` |
| boucle de redémarrage (`restart: unless-stopped`) | `die`, `start`, `die`, `start`… à intervalle croissant |

Un arrêt qui n'a pas été demandé se reconnaît donc à un `die` sans `kill` juste
avant. Mais un arrêt demandé par ForgeNet passe aussi par `kill` (redéploiement,
suppression, bouton « Arrêter ») : c'est ForgeNet qui doit dire ce qu'il a
demandé, pas les seuls événements.

## Décision

### Voir la panne : les événements de Docker, et un relevé qui les vérifie

- **Un abonnement aux événements de Docker** (`Events`, filtré sur les
  conteneurs) donne la panne en quelques secondes : `die`, `oom`,
  `health_status: unhealthy`, et la boucle de redémarrage (trois `die` ou plus
  en cinq minutes pour le même service).
- **Un relevé toutes les 60 secondes** liste tous les conteneurs, arrêtés
  compris, avec leur état et leur santé. Il est la source de vérité : il
  rattrape ce que l'abonnement a manqué (serveur redémarré, flux coupé, démon
  relancé) et ferme les alertes dont le service est revenu. À la reprise du
  flux, ForgeNet redemande les événements depuis le dernier reçu (`since`) ; le
  démon n'en garde qu'un nombre limité, d'où le relevé.
- **Ce qui est suivi** : les services des applications (stacks `forgenet-*`) et
  les conteneurs de ForgeNet lui-même (Caddy). Le serveur ne peut pas prévenir
  de sa propre panne : la documentation conseille une surveillance placée
  ailleurs (#168).
- **La santé entre au contrat** : `Container` gagne le résultat de la sonde
  (`healthy`, `unhealthy`, `starting`, ou vide sans sonde), pour que le
  dashboard montre ce que l'alerte a vu.

### Ce qui n'ouvre pas d'alerte

ForgeNet note ce qu'il demande avant de le faire, comme la pause des
sauvegardes (#192) : **un déploiement, un redéploiement, une suppression ou un
arrêt depuis le dashboard** ouvrent une fenêtre pour les services concernés.
Un `die` dans cette fenêtre n'est pas une panne. La fenêtre se ferme à la fin de
l'opération, et un service arrêté depuis le dashboard reste « arrêté
volontairement » jusqu'à ce qu'on le redémarre.

Un `docker stop` lancé à la main sur le serveur, hors de ForgeNet, donne un
`kill` puis `stop` : traité comme un arrêt demandé, sans alerte. Un `die` seul,
un `oom`, une sonde malade ou une boucle de redémarrage sont des pannes.

Un arrêt du démon Docker ou un redémarrage de la machine donne aussi `kill`,
`stop` et `die` à chaque conteneur : ce n'est pas un arrêt à la main. Sans
distinction, un service qui ne repart pas ensuite passerait pour arrêté
volontairement, et personne ne serait prévenu. ForgeNet repère donc l'arrêt du
démon (l'événement `daemon` du flux, ou un flux coupé suivi d'un démon
relancé) et, au premier relevé qui suit, compare chaque service à son état
attendu : un service qui tournait avant et ne tourne plus ouvre une alerte,
quels que soient les événements reçus avant l'arrêt.

### Ouvrir et fermer une alerte

- **Un délai de 60 secondes avant l'envoi** : un service qui redémarre seul et
  repart en marche, sain, dans ce délai ne donne aucun message. L'alerte reste
  visible dans le dashboard, marquée « résolue seule ».
- **Une seule alerte ouverte par service et par cause.** Une panne qui dure ne
  donne qu'un message, puis un autre au retour à la normale : le service est en
  marche, et sain s'il a une sonde, pendant 60 secondes de suite.
- **Une boucle de redémarrage** n'ouvre qu'une alerte, même si chaque `die`
  ressemble à une nouvelle panne.
- Les seuils (délai, nombre de redémarrages) sont des constantes du code, pas
  des réglages, tant que les essais avec de vrais utilisateurs (#184) n'ont pas
  montré qu'il en faut.

### Garder en base, y compris ce qui doit partir

- **Les alertes et leur historique sont en base** (une table `alerts` : service,
  cause, ouverte le, fermée le, état de l'envoi), et survivent au redémarrage du
  serveur.
- **Les envois en attente aussi** : une table d'envois (destinataire, alerte,
  essais, prochain essai), lue par un expéditeur qui reprend après un
  redémarrage. `mail.Outbox` reste pour les e-mails des comptes, dont la perte
  au redémarrage n'a pas d'effet durable (l'utilisateur redemande le lien).
- **L'historique est gardé 90 jours**, puis effacé chaque jour. Assez pour
  retrouver la panne du mois dernier, peu de place : quelques lignes par panne.

### Prévenir

- **Destinataires** : par défaut, les administrateurs actifs. La liste se règle
  dans le dashboard, réservée aux administrateurs (#208).
- **Sans relais SMTP**, l'alerte reste visible dans le dashboard, qui dit
  qu'aucun e-mail ne part et renvoie au réglage du relais.
- **Le message ne contient** ni secret, ni extrait de journal d'application :
  le nom de l'application et du service, la cause en français clair (« arrêté
  avec le code 3 », « mémoire insuffisante », « sonde de santé en échec »,
  « redémarre en boucle »), l'heure, et le lien vers l'application dans le
  dashboard. Une application peut écrire des données sensibles dans ses
  journaux (#185) : ils ne sortent pas du serveur par une alerte.
- Les e-mails suivent l'ADR-0016 : texte brut et HTML, sans image distante.

### Dans le dashboard

La liste des alertes ouvertes et passées, avec leur cause et leurs dates ;
les membres la voient comme ils voient les conteneurs, et seuls les
administrateurs règlent les destinataires.

## Options écartées

- **Le relevé seul, sans les événements** : simple, mais une panne est vue
  jusqu'à 60 secondes plus tard, et un conteneur qui plante et repart entre deux
  relevés n'est jamais vu. Une boucle de redémarrage rapide passerait inaperçue.
- **Les événements seuls** : rapides, mais une coupure du flux ou un
  redémarrage de ForgeNet font perdre des pannes, et rien ne ferme une alerte
  dont l'événement de retour a été manqué.
- **Étendre le relevé des mesures (ADR-0010)** pour qu'il suive aussi les
  conteneurs arrêtés : il mesure toutes les 10 secondes ce qui tourne ; lui
  ajouter l'état de tout le reste mêlerait deux rythmes et deux besoins.
- **Garder la file d'envoi en mémoire**, comme `mail.Outbox` : une alerte de
  panne perdue au redémarrage, c'est précisément la panne qu'on n'apprend pas.
- **Alerter sans délai** : chaque redéploiement manqué, chaque redémarrage de
  quelques secondes enverrait un e-mail ; l'administrateur cesserait de les
  lire.

## Conséquences

- Une table `alerts`, une table d'envois, et une purge quotidienne.
- Le contrat gagne la santé d'un conteneur, et un service d'alertes (liste,
  destinataires), à classer dans le tableau des accès (#208).
- Les opérations de ForgeNet (déploiement, suppression, arrêt, pause des
  sauvegardes) notent leur fenêtre avant d'agir : un oubli là donnerait une
  fausse alerte, que les tests de chaque opération doivent couvrir.
- Un abonnement permanent au démon Docker, repris après chaque coupure.
- #170 (disque) et #171 (autres canaux) réutilisent la table, l'expéditeur et
  les destinataires.

## À essayer avant de livrer

- Un vrai conteneur arrêté de force, une sonde qui échoue, une boucle de
  redémarrage, un manque de mémoire : chacun ouvre une alerte, un seul message,
  puis un message de retour.
- Un redéploiement et une suppression depuis le dashboard : aucune alerte.
- Le serveur redémarré pendant une panne, et pendant un envoi en attente :
  l'alerte reste ouverte, l'envoi part.
- Le démon Docker relancé : l'abonnement reprend, le relevé rattrape.
- Le démon arrêté puis relancé, et la machine redémarrée, avec un service qui
  ne repart pas (`restart: "no"`) : une alerte s'ouvre pour lui, aucune pour
  ceux qui sont repartis.
