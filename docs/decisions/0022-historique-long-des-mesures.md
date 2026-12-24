# ADR-0022 : historique long des mesures

- Statut : proposé
- Date : 2026-12-24
- Contexte : issue #186 (observabilité, discussion #155) ; complète
  l'ADR-0010 (historique court, en mémoire) sans le remplacer

## Contexte

ForgeNet garde la dernière heure de mesures en mémoire, et l'historique repart
de zéro à chaque redémarrage (ADR-0010). On ne voit donc ni ce qui s'est passé
la nuit dernière, ni un disque qui se remplit semaine après semaine. L'ADR-0010
renvoyait l'historique long à un ticket à part : c'est celui-ci. Trois questions
avant le code : où écrire, à quel pas, et combien de place sur un petit serveur
avec vingt conteneurs.

## Mesure du 2026-12-24

Une base SQLite de la forme décidée plus bas, remplie de valeurs au hasard pour
**20 services**, sur un poste de développement (disque SSD) :

| | |
|---|---|
| 7 jours à la minute et 90 jours à l'heure, hôte compris | **14 Mio** |
| La même chose avec l'identifiant Docker (64 caractères) dans chaque ligne | 29 Mio |
| Écrire une minute (20 services et l'hôte, une transaction) | 0,11 ms |
| Lire un jour à la minute pour un service (1 440 points) | 0,3 ms |
| Lire 90 jours à l'heure pour un service | 1,2 ms |
| Effacer un jour de minutes (28 800 lignes) | 18 ms |

À refaire sur un petit VPS avant de livrer : le disque y est plus lent, mais
l'ordre de grandeur laisse de la marge.

## Décision

### Le pas : des moyennes par minute, puis par heure

- Le relevé de fond reste celui de l'ADR-0010 : l'hôte toutes les 5 s, chaque
  conteneur toutes les 10 s, la dernière heure en mémoire pour le direct. **Le
  direct garde son rythme et sa consommation.**
- **Chaque minute**, ForgeNet écrit une ligne par service et une pour l'hôte :
  la moyenne et le maximum du processeur et de la mémoire, les compteurs de
  réseau et de disque, l'occupation du stockage pour l'hôte, et le nombre de
  mesures de la minute. Le maximum garde les pointes qu'une moyenne effacerait.
- **Chaque heure**, les minutes de l'heure écoulée deviennent une ligne à l'heure,
  calculée de la même façon.
- Écrire toutes les 5 secondes userait le disque pour une précision que
  personne ne regarde au-delà de l'heure : le direct la donne déjà.

### La durée : 7 jours à la minute, 90 jours à l'heure, réglables

- Par défaut, **7 jours à la minute** (la nuit dernière, la semaine écoulée) et
  **90 jours à l'heure** (le disque qui se remplit, la tendance d'un trimestre).
- Les deux durées se règlent dans le dashboard, réservé aux administrateurs, de
  1 à 30 jours pour les minutes et de 7 à 730 jours pour les heures. La place
  estimée s'affiche à côté du réglage, d'après le nombre de services.
- Le ménage passe une fois par heure, avec l'agrégation.

### La clé : le service, pas le conteneur

Un redéploiement crée un nouveau conteneur, avec un nouvel identifiant :
l'historique suivrait le conteneur et repartirait de zéro à chaque déploiement.
Il suit donc **le service** (application et service du fichier Compose), par un
numéro court tiré d'une table `metric_series`. C'est aussi ce qui divise la
place par deux (mesure ci-dessus). Les conteneurs de ForgeNet lui-même (Caddy)
ont leur série, et l'hôte la sienne.

Une application supprimée garde son historique jusqu'au bout de la durée, puis
il s'efface avec le reste : on peut encore voir ce qui s'est passé avant la
suppression.

### Où écrire : un fichier SQLite à part, dans le volume de données

- **`mesures.db`**, à côté de `forgenet.db`, avec ses propres migrations. Pas
  dans `forgenet.db` : la sauvegarde faite avant chaque mise à jour copie
  `forgenet.db`, et cinq sauvegardes gardées porteraient chacune l'historique,
  sans utilité pour revenir en arrière. Un fichier à part évite aussi que les
  écritures de chaque minute se disputent le verrou de la base principale.
- **L'historique survit à un redémarrage et à une mise à jour** : le fichier est
  dans le volume de données, que la mise à jour garde. Il n'entre pas dans les
  sauvegardes de ForgeNet ; le perdre ne perd que des courbes.
- Mode WAL et `synchronous=NORMAL`, comme la base principale : une coupure de
  courant peut coûter la dernière minute, pas plus.

### Les trous restent des trous

Une minute sans mesure (serveur arrêté, démon Docker injoignable) n'a pas de
ligne. Le dashboard trace un trou, jamais une ligne droite entre deux points
éloignés : un historique qui invente des valeurs ferait croire que tout allait
bien pendant la panne.

### Dans le dashboard et le contrat

- L'écran Surveillance propose 1 heure (le direct), 1 jour, 1 semaine, 1 mois et
  3 mois ; la période choisit la résolution (minute jusqu'à 7 jours, heure
  au-delà).
- `QuerySystemMetrics` et `QueryContainerMetrics` gardent leur forme : une plage
  plus longue que l'heure en mémoire est lue dans `mesures.db`, à la résolution
  qui convient. Les membres y ont accès, comme aujourd'hui.

## Options écartées

- **Tout dans `forgenet.db`** : une seule base, mais chaque sauvegarde d'avant
  mise à jour grossit d'autant, et le verrou est partagé.
- **Une base de séries temporelles** (Prometheus, VictoriaMetrics, InfluxDB) :
  plus puissante, mais un service de plus à installer, surveiller et mettre à
  jour sur un petit serveur, pour un besoin que quelques Mio de SQLite couvrent.
  L'export vers Prometheus pourra venir après la 1.0 pour qui en a déjà un.
- **Des fichiers circulaires (RRD)** : place fixe et très faible, mais une
  dépendance pour un format que personne d'autre ne lit, et des requêtes moins
  simples que du SQL.
- **Écrire chaque mesure brute** : 20 services toutes les 10 s, c'est plus de
  170 000 lignes par jour pour aucun gain visible au-delà de l'heure.

## Conséquences

- Un fichier de plus dans le volume de données, environ 14 Mio pour 20 services
  avec les durées par défaut, à ajouter aux recommandations de place disque.
- Une écriture par minute et une agrégation par heure, dans le relevé de fond.
- `QuerySystemMetrics` et `QueryContainerMetrics` lisent deux sources selon la
  plage : les tests couvrent la jonction entre la mémoire et le disque.
- Le réglage des durées entre au contrat, à classer dans le tableau des accès
  (#208).
- L'alerte de disque (#170) pourra s'appuyer sur la tendance gardée ici pour
  dire « plein dans environ N jours », dans un second temps.

## À essayer avant de livrer

- La place et la durée d'écriture sur un VPS de 2 Go à disque lent.
- Un redémarrage du serveur et une mise à jour : l'historique est toujours là, et
  le trou du redémarrage se voit comme un trou.
- Un redéploiement : la courbe du service continue.
- Le ménage, avec une horloge simulée.
