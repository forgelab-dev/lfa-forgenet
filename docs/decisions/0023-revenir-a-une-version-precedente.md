# ADR-0023 : revenir à la version précédente d'une application

- Statut : proposé
- Date : 2026-12-24
- Contexte : issue #204, première étape du cycle de déploiement (#203) ;
  s'appuie sur les ADR-0003 (stacks Compose), 0004 (exécution des
  déploiements), 0012 (fichier Compose complémentaire) et 0019 (valeurs des
  installations)

## Contexte

L'historique d'une application montre ses déploiements et permet de redéployer,
pas de revenir à une version précédente. Après un déploiement raté, il faut
retrouver l'ancien fichier et le redéployer à la main. Le contrat prévoit déjà
`RollbackDeployment`, et le schéma les états `rolling_back` et `rolled_back`
(migration 0002), sans que rien ne s'en serve.

Un point manque pour revenir **exactement** en arrière : ForgeNet garde le
fichier Compose de chaque déploiement, mais pas l'image qui tournait. Une
étiquette comme `latest` ou `16` peut avoir bougé depuis : redéployer l'ancien
fichier tirerait alors une autre image que celle d'hier.

## Décision

### Ce qui est remis, et ce qui ne l'est pas

Revenir à un déploiement réussi, c'est le redéployer **tel qu'il tournait** :

- son fichier Compose ;
- ses valeurs d'installation (ADR-0019), chiffrées comme elles l'étaient ;
- **ses images, par leur empreinte** ;
- les liaisons à une base du Marketplace (ADR-0018), refaites comme après tout
  déploiement.

Ne sont **pas** remis :

- **les données des volumes** : elles relèvent des sauvegardes (#167). Revenir
  en arrière avec des données écrites par la nouvelle version peut ne pas
  marcher, par exemple si celle-ci a migré sa base. Le dashboard le dit avant de
  confirmer, et propose de restaurer une sauvegarde faite avant le déploiement
  quand il en existe une ;
- **les domaines** : ils sont réglés à part, et le restent.

### Les images notées par leur empreinte

- Après un déploiement réussi, ForgeNet note pour chaque service l'image
  demandée, son empreinte de registre (`RepoDigests`) quand elle existe, et
  l'identifiant local de l'image. Une table `deployment_images` les garde.
- Un retour arrière redéploie l'ancien fichier avec un **fichier Compose
  complémentaire**, comme pour la politique de redémarrage (ADR-0012), qui
  remplace l'image de chaque service par `nom@sha256:…`. Le fichier de
  l'utilisateur reste le sien, affiché tel qu'il l'a écrit.
- Une image construite sur le serveur (#205) n'a pas d'empreinte de registre :
  elle est désignée par son identifiant local, et porte l'identifiant du
  déploiement qui l'a produite.
- **Une image introuvable**, ni sur le serveur ni sur son registre : refus avant
  de commencer, avec le service et l'image en cause, et ce qu'il est possible de
  faire (redéployer la version voulue depuis son fichier).

### Le retour arrière à la demande

- Un bouton « Revenir à cette version » sur un déploiement réussi de
  l'historique, réservé aux administrateurs (#208), avec le même suivi en direct
  qu'un déploiement.
- C'est un nouveau déploiement : `RollbackDeployment` crée un déploiement dont
  la source est celle de la version visée, `PreviousDeploymentID` celle qui
  tournait, et dont l'auteur est l'administrateur. L'historique garde ainsi
  toute la suite des versions.
- Inscrit au journal d'audit.

### Le retour automatique quand le contrôle de santé échoue

- Un déploiement qui échoue à son contrôle de santé (l'étape `health_checking`
  de l'ADR-0004) passe en `rolling_back`, et ForgeNet redéploie seul le dernier
  déploiement réussi de l'application, images comprises. Il finit en
  `rolled_back`, avec la raison de l'échec et la version remise.
- **Un seul essai** : si le retour arrière échoue à son tour, l'application est
  laissée telle quelle, en échec, et l'administrateur est prévenu (ADR-0021).
  Pas de boucle.
- **Réglable par application**, actif par défaut. Il ne s'applique pas au
  premier déploiement d'une application, qui n'a rien à remettre, ni à un échec
  avant le démarrage des services (fichier invalide, image introuvable) : rien
  n'a été remplacé.
- `TriggeredBy` vaut `system:auto-rollback` pour le déploiement de retour.
- **Le retour automatique ne remet pas les données en arrière**, et personne ne
  le voit venir : le dashboard prévient avant un retour manuel, pas avant
  celui-ci. Si la nouvelle version a migré sa base avant que sa sonde échoue,
  revenir seul à l'ancienne peut casser davantage (une ancienne version sur un
  schéma plus récent). Une application se déclare donc **« sans retour
  automatique »** dans ses réglages ; c'est conseillé pour toute application qui
  migre sa base au démarrage. Dans ce cas, l'échec de la sonde laisse le
  déploiement en échec et prévient l'administrateur, qui choisit : retour
  manuel, avec l'avertissement, ou correction.

### Les versions gardées

- ForgeNet ne supprime aucune image de lui-même. Les **cinq** derniers
  déploiements réussis d'une application restent des cibles de retour arrière ;
  au-delà, le bouton disparaît, et leurs images peuvent être nettoyées.
- Le nombre de versions gardées et la place prise par leurs images sont visibles
  sur la fiche de l'application. Le chiffre de cinq est à confirmer par la mesure
  prévue dans #204, sur un petit VPS.

## Options écartées

- **Redéployer l'ancien fichier tel quel** : simple, mais `latest` ou une
  étiquette de version mineure tirent une autre image que celle qui tournait :
  ce ne serait pas un retour en arrière.
- **Réécrire le fichier de l'utilisateur** avec les empreintes : il ne
  reconnaîtrait plus son fichier dans l'historique, et le redéployer ensuite
  figerait des images qu'il voulait voir suivre une étiquette.
- **Arrêter la nouvelle version et relancer les anciens conteneurs** sans les
  recréer : Compose les recrée de toute façon dès que la configuration diffère,
  et ils peuvent avoir été supprimés.
- **Retour automatique sans limite** : une version précédente elle-même cassée
  ferait boucler les déploiements.

## Conséquences

- Une table `deployment_images`, remplie après chaque déploiement réussi.
- Un fichier Compose complémentaire de plus, pour les images, à côté de celui de
  la politique de redémarrage.
- `RollbackDeployment` est implémenté ; un réglage par application pour le
  retour automatique entre au contrat, à classer dans le tableau des accès
  (#208).
- Le dashboard montre, avant de confirmer, que les données ne reviennent pas en
  arrière.

## À essayer avant de livrer

- Un déploiement volontairement cassé (sonde qui échoue) revient seul à la
  version d'avant, sur une vraie stack.
- Une étiquette déplacée entre deux déploiements : le retour arrière remet bien
  l'ancienne image.
- Une application réglée « sans retour automatique », dont la sonde échoue :
  elle reste en échec, l'administrateur est prévenu, rien n'est redéployé.
- Une image supprimée du serveur et absente du registre : refus avant de
  commencer.
- La place prise par cinq versions d'une application courante sur un VPS de
  2 Go, pour confirmer le chiffre par défaut.
