# RustFS

RustFS est un service de stockage objet compatible avec l'API Amazon S3. Il permet de stocker et de récupérer des fichiers depuis des applications.

## Accès

| Interface | Port | Description |
|---|---:|---|
| API S3 | 9000 | Accès au stockage objet |
| Console Web | 9001 | Administration du stockage |

## Variables

| Variable | Description |
|---|---|
| `RUSTFS_ACCESS_KEY` | Clé d'accès générée par ForgeNet |
| `RUSTFS_SECRET_KEY` | Clé secrète générée par ForgeNet |

Les deux variables sont obligatoires et doivent rester confidentielles.

## Connexion depuis une application

Depuis une autre application du réseau interne ForgeNet, utilisez les paramètres suivants :

- **Endpoint S3 :** `http://rustfs:9000`
- **Access Key :** valeur de `RUSTFS_ACCESS_KEY`
- **Secret Key :** valeur de `RUSTFS_SECRET_KEY`
- **Région :** `us-east-1`
- **Bucket :** nom du bucket créé dans RustFS.

L'application cliente doit être connectée au même réseau Docker que le service RustFS pour pouvoir utiliser cet endpoint.

Configurez votre client S3 pour utiliser cet endpoint plutôt que celui d'AWS.

## Persistance

Les données sont conservées dans le volume Docker nommé `rustfs_data`, monté dans le conteneur sur `/data`. Elles restent disponibles après le redémarrage du service.
