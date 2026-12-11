# Valkey

Valkey est un magasin de données en mémoire utilisé notamment comme cache et comme base de données clé-valeur. Il est compatible avec le protocole Redis.

Cette alternative est retenue en raison de sa licence BSD-3-Clause.

## Configuration

La variable suivante est requise :

| Variable | Description |
|---|---|
| `VALKEY_PASSWORD` | Mot de passe utilisé pour authentifier les connexions. Il est généré automatiquement par ForgeNet. |

## Connexion depuis une application

Pour qu'une application le joigne, reliez-la dans le dashboard : page **Bases
de données**, **Relier une application** sous cette installation, puis
choisissez l'application et le service de son fichier Compose qui parle à
Valkey (par exemple `web`). Seul ce service entre sur le réseau interne de
Valkey ; le reste de l'application ne le voit pas. La page affiche aussi
l'adresse à utiliser, et **Délier** retire l'accès.

Une fois reliée, l'application se connecte avec les paramètres suivants :

- **Hôte :** `valkey.<projet>.forgenet.internal`
- **Port :** `6379`
- **Mot de passe :** valeur de `VALKEY_PASSWORD`
- **Protocole :** Redis

Le port n'est pas publié sur l'hôte : seules les applications reliées joignent Valkey.

## Persistance

Les données sont stockées dans le volume Docker nommé `data`, monté sur `/data`.

L'option AOF (Append Only File) est activée afin de conserver les écritures et de permettre la récupération des données après un redémarrage.
