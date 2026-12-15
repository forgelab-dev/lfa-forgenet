# ADR-0017 : télémétrie opt-in, compter les installations actives

- Statut : accepté. Principes validés par le porteur du projet le
  2026-11-20 ; les trois points ouverts, tranchés en fin de document, ont
  été validés en revue le 2026-12-14 (PR #159)
- Date : 2026-11-20
- Contexte : ticket #109 ; matrice fonctionnelle §1.8 ; document de projet
  §6 (indicateurs de la phase 1)

## Contexte

On ne sait pas combien de serveurs font tourner ForgeNet. La vérification
des mises à jour (ADR-0011) interroge l'API de GitHub directement : nous ne
voyons pas ces appels. Les statistiques de GitHub ne servent pas non plus :
les clones viennent surtout de la CI, les téléchargements surtout de nos
serveurs de test.

Le document de projet fait pourtant du nombre d'installations actives un
indicateur de la phase 1, à une condition : « télémétrie opt-in uniquement,
jamais forcée », parce que ForgeNet promet que rien ne quitte le serveur
sans l'accord de son administrateur.

## Décision

### Le consentement

- **Désactivée par défaut**, sur une nouvelle installation comme sur un
  serveur mis à jour. Sans accord explicite, rien ne part.
- **Proposée deux fois, jamais imposée** :
  - `install.sh` pose la question, réponse « non » par défaut ; sans
    terminal (cloud-init), elle reste désactivée ; `--telemetry on` ou
    `--telemetry off` répond d'avance ;
  - la page **Réglages** (administrateurs) l'active ou la désactive.
- **Désactivable à tout moment**, effet immédiat : plus aucun envoi.
- Chaque changement est noté au journal d'audit (`telemetry.enable`,
  `telemetry.disable`), avec le compte qui l'a fait.

### Ce qui part, et rien d'autre

Un seul message, en JSON :

```json
{
  "schema": 1,
  "id": "3f6c0b0e9a1d4c2f8e5b7a6d1c0e9f42",
  "version": "0.12.0",
  "arch": "amd64"
}
```

- `id` : 16 octets tirés au hasard à l'activation, en hexadécimal. Il ne
  dérive de rien (ni machine, ni domaine, ni compte). Désactiver l'efface ;
  réactiver en tire un nouveau, qu'on ne peut pas relier à l'ancien.
- `version` et `arch` : la version de ForgeNet et l'architecture
  (`amd64`, `arm64`).
- **Jamais** : domaine, adresse IP du serveur, nom ou nombre de comptes,
  applications déployées, journaux, métriques, configuration.

### La transparence

- La page Réglages affiche, avant l'activation, le message exact qui
  partira et l'adresse qui le reçoit, avec un lien vers cet ADR.
- Le code qui construit le message est le seul à l'envoyer, et un test
  vérifie qu'il ne contient que ces champs.

### Le destinataire et la fréquence

- Un point de collecte à nous, sur un domaine de LucidForge Africa
  (`https://telemetrie.lucidforgeafrica.com/v1/ping`). GitHub ne peut pas
  servir : il ne nous montre pas qui l'interroge.
- **Une fois par jour**, à une heure tirée au hasard pour étaler les
  envois, en HTTPS seulement. Un échec est ignoré, sans nouvel essai avant
  le lendemain : un serveur hors ligne ou derrière un pare-feu ne remarque
  rien.
- À la désactivation, un dernier message demande l'effacement de l'`id`
  côté collecte.

### Ce que le point de collecte garde

- Par `id` : version, architecture, date du premier et du dernier message.
- **Pas l'adresse IP** : il la voit le temps de la connexion, comme tout
  serveur web, mais ne l'écrit ni en base ni dans ses journaux.
- Une installation est **active** si son `id` s'est manifesté dans les
  30 derniers jours. Un `id` silencieux depuis 90 jours est effacé.
- Les chiffres sortent agrégés : nombre d'installations actives, par
  version et par architecture.

## Retour arrière

- Côté serveur ForgeNet : désactiver suffit, et une version antérieure
  n'envoie rien.
- Côté collecte : l'arrêter n'a aucun effet sur les serveurs, dont les
  envois échouent en silence.

## Points ouverts, tranchés le 2026-12-14

Proposés et validés en revue (PR #159), ils font partie de la décision.

### 1. L'hébergement du point de collecte

**Décision : une fonction Cloudflare Pages et une base D1.**

- Le point de collecte est une seule fonction (Pages Functions) qui reçoit
  le message et met à jour la ligne de cet `id` dans une base D1.
- **Validation stricte** : tout message qui contient une autre clé que
  `schema`, `id`, `version` et `arch` est rejeté ; `id` doit faire
  exactement 32 caractères hexadécimaux ; au-delà d'une petite taille
  (1 Kio), le message est refusé sans être lu.
- **Effacement réel** : le dernier message envoyé à la désactivation
  supprime aussitôt la ligne de cet `id` dans la base D1, dont l'historique
  technique la garde encore quelques jours (voir les précisions plus bas).
- **Le domaine ne bouge pas.** Pour un sous-domaine, Pages n'exige pas
  que le domaine soit géré par Cloudflare : un enregistrement `CNAME`
  `telemetrie` vers le projet `*.pages.dev`, chez l'hébergeur DNS actuel,
  suffit. Un Worker seul demanderait de déplacer tout le domaine chez
  Cloudflare, ce qui touche à tous nos autres services.
- **Pas d'adresse IP écrite.** La fonction ne lit pas l'en-tête
  `CF-Connecting-IP`, n'écrit en base que les champs ci-dessus, et les
  journaux de Cloudflare (Workers Logs, Logpush) restent désactivés dans
  la configuration du projet. Cloudflare voit l'adresse le temps de la
  connexion, comme tout serveur web. La page Réglages dit explicitement
  que l'adresse IP n'est jamais enregistrée. La mise en ligne vérifie que
  ces journaux sont bien désactivés sur le projet.
- **Le code est dans ce dépôt**, dans `deploy/telemetrie/`, avec ses
  tests : chacun peut vérifier ce que la collecte garde.
- L'offre gratuite de Cloudflare couvre le volume attendu (un message par
  installation et par jour).

Écartés :

- **un petit service Go à part** : il faudrait un serveur à faire tourner,
  mettre à jour et surveiller, pour quelques requêtes par jour ;
- **une page sur un hébergement mutualisé existant** : ses journaux
  d'accès gardent les adresses IP, sans moyen de les couper, ce que la
  décision interdit.

### 2. Publier les chiffres

**Décision : usage interne d'abord.** Tant que les installations
actives se comptent sur les doigts, un chiffre public n'apprend rien et
donne une image fausse. On publiera les chiffres agrégés (installations
actives, par version et par architecture) quand ils auront un sens, au
plus tard avec la 1.0, ou plus tôt si le nombre d'installations actives
devient significatif ; ce sera une nouvelle décision, notée ici.

### 3. La question d'`install.sh`

**Décision :** posée après la création du compte administrateur,
réponse « non » par défaut.

```text
Statistiques d'usage (facultatif)
Une fois par jour, ForgeNet peut envoyer un identifiant tiré au hasard,
sa version et son architecture, rien d'autre, pour que l'équipe sache
combien d'installations sont actives. Vous pourrez changer d'avis à tout
moment dans Réglages.
Activer ? [o/N] :
```

- `--telemetry on` ou `--telemetry off` répond d'avance ; sans terminal,
  elle reste désactivée.
- Une mise à jour (`--update`) ne pose pas la question : le réglage reste
  celui de la page Réglages.

### Précisions de mise en œuvre (2026-12-15)

Notées en écrivant le point de collecte et pendant sa revue (PR #165).

- **Les dates sont au jour près**, sans l'heure : c'est assez pour compter
  les installations actives.
- **L'effacement après 90 jours de silence se fait à chaque message reçu** :
  Cloudflare Pages n'a pas de tâche planifiée. Si plus aucune installation
  n'écrivait, les dernières lignes resteraient en base, sans compter comme
  actives.
- **Une ligne effacée reste un temps dans l'historique de D1.** Elle quitte
  la base aussitôt, mais Cloudflare garde de quoi restaurer la base
  ([Time Travel](https://developers.cloudflare.com/d1/reference/time-travel/)) :
  7 jours avec l'offre gratuite, 30 avec l'offre payante, sans moyen de le
  désactiver. Passé ce délai, la ligne disparaît.
- **Les journaux** : Pages ne les conserve pas et n'offre ni Workers Logs ni
  Logpush. Il n'y a donc rien à désactiver à la mise en ligne.
- **Le compte n'est pas protégé contre la triche.** Sans lire l'adresse IP,
  la collecte ne peut pas reconnaître quelqu'un qui enverrait de faux
  identifiants. C'est accepté pour un usage interne, et à revoir avant de
  publier un chiffre.

### Découpage de l'implémentation

1. Serveur ForgeNet : le réglage, l'envoi quotidien, le journal d'audit et
   le test qui vérifie les champs du message.
2. Dashboard : la page Réglages avec le message exact avant activation.
3. `install.sh` : la question et `--telemetry`.
4. Le point de collecte dans `deploy/telemetrie/`, puis sa mise en ligne.

## Conséquences

- L'indicateur « installations Community actives » devient mesurable, sur
  la seule part des administrateurs qui l'acceptent : c'est un plancher,
  pas un total.
- Un nouveau service à faire tourner et à surveiller.
- La promesse « rien ne quitte le serveur sans votre accord » reste vraie et
  vérifiable dans le code.
