# Point de collecte de la télémétrie

Reçoit le message quotidien des serveurs ForgeNet dont l'administrateur a
accepté les statistiques d'usage
([ADR-0017](../../docs/decisions/0017-telemetrie-opt-in.md)), et compte les
installations actives. C'est une fonction Cloudflare Pages et une base D1,
servies sur `https://telemetrie.lucidforgeafrica.com/v1/ping`.

Installer ForgeNet ne demande rien d'ici : ce dossier ne sert qu'à l'équipe
qui tient la collecte, et à qui veut vérifier ce qu'elle garde.

## Ce qui est gardé

Une ligne par installation, et rien d'autre
([`migrations/0001_installations.sql`](migrations/0001_installations.sql)) :

| Colonne | Contenu |
|---|---|
| `id` | identifiant tiré au hasard par le serveur à l'activation |
| `version` | version de ForgeNet |
| `arch` | `amd64` ou `arm64` |
| `first_seen`, `last_seen` | jour du premier et du dernier message, sans l'heure |

L'adresse IP n'est ni lue ni écrite, et Cloudflare Pages ne conserve pas de
journaux. La ligne est effacée de la base quand l'administrateur désactive
les statistiques, ou après 90 jours sans message. L'historique technique de
Cloudflare D1 ([Time Travel](https://developers.cloudflare.com/d1/reference/time-travel/)),
qu'on ne peut pas désactiver, la garde encore 7 jours avec l'offre gratuite,
30 avec l'offre payante, puis elle disparaît.

## Les requêtes

| Requête | Corps | Effet |
|---|---|---|
| `POST /v1/ping` | `{"schema", "id", "version", "arch"}` | note ou met à jour l'installation |
| `DELETE /v1/ping` | `{"schema", "id"}` | efface l'installation |

Réponses : `204` si c'est fait, `400` si un champ manque, est en trop ou mal
formé, `405` pour une autre méthode, `413` au-delà de 1 Kio, `415` si le corps
n'est pas annoncé en JSON. Aucune requête ne permet de lire la base.

Les messages acceptés et refusés sont dans
[`testdata/telemetrie/messages.json`](../../testdata/telemetrie/messages.json),
dont les tests Go du client se servent aussi.

## Tester

Il faut Node 26, `openssl`, et Go pour le dernier essai. Aucun compte
Cloudflare n'est nécessaire : tout tourne sur la machine.

```bash
npm ci
npm run typecheck
npm test              # la collecte, sur le moteur de Cloudflare en local
npm run test:client   # le vrai client de ForgeNet contre cette collecte
```

## Mettre en ligne

La première fois, depuis ce dossier, avec un compte Cloudflare
(`npx wrangler login`) :

1. `npx wrangler d1 create forgenet-telemetrie`, puis reporter le
   `database_id` affiché dans `wrangler.toml` (ce n'est pas un secret).
2. `npm run migrer` crée la table.
3. `npx wrangler pages project create forgenet-telemetrie --production-branch main`.
4. `npm run publier`.
5. Dans le tableau de bord Cloudflare, projet `forgenet-telemetrie`, onglet
   « Custom domains » : ajouter `telemetrie.lucidforgeafrica.com`.
6. **Ensuite seulement**, chez l'hébergeur DNS : un enregistrement `CNAME`
   `telemetrie` vers `forgenet-telemetrie.pages.dev`. Dans l'ordre inverse,
   Cloudflare répond par une erreur 522.

Pour les versions suivantes : `npm run migrer` s'il y a une nouvelle
migration, puis `npm run publier`.

Vérifier après chaque mise en ligne, effacement compris :

```bash
url=https://telemetrie.lucidforgeafrica.com/v1/ping
id=$(openssl rand -hex 16)
curl -si "$url" -H 'Content-Type: application/json' \
  -d "{\"schema\":1,\"id\":\"$id\",\"version\":\"0.0.0\",\"arch\":\"amd64\"}" | head -1
npm run chiffres      # une installation en 0.0.0
curl -si -X DELETE "$url" -H 'Content-Type: application/json' \
  -d "{\"schema\":1,\"id\":\"$id\"}" | head -1
npm run chiffres      # elle a disparu
```

## Lire les chiffres

`npm run chiffres` donne les installations actives (un message dans les
30 derniers jours), au total puis par version et par architecture. Ils
restent internes pour l'instant (ADR-0017).

Deux limites à garder en tête : ne sont comptés que les serveurs dont
l'administrateur a accepté, et rien n'empêche quelqu'un d'envoyer de faux
identifiants, puisque la collecte ne regarde pas d'où viennent les messages.
