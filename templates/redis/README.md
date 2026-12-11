# Valkey

Valkey est un magasin de données en mémoire utilisé notamment comme cache et comme base de données clé-valeur. Il est compatible avec le protocole Redis.

Cette alternative est retenue en raison de sa licence BSD-3-Clause.

## Configuration

La variable suivante est requise :

| Variable | Description |
|---|---|
| `VALKEY_PASSWORD` | Mot de passe utilisé pour authentifier les connexions. Il est généré automatiquement par ForgeNet. |

## Connexion depuis une application

Les applications déployées sur le même réseau interne peuvent se connecter au service avec les paramètres suivants :

- **Hôte :** `valkey.<projet>.forgenet.internal`
- **Port :** `6379`
- **Mot de passe :** valeur de `VALKEY_PASSWORD`
- **Protocole :** Redis

Le port n'est pas publié sur l'hôte. L'accès est prévu pour les applications du réseau interne.

## Persistance

Les données sont stockées dans le volume Docker nommé `data`, monté sur `/data`.

L'option AOF (Append Only File) est activée afin de conserver les écritures et de permettre la récupération des données après un redémarrage.
