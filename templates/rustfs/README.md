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

Pour qu'une application puisse accéder à RustFS, reliez-la dans le dashboard : page **Bases de données**, **Relier une application** sous cette installation, puis choisissez l'application et le service de son fichier Compose qui doit accéder au stockage. La page affiche également l'adresse à utiliser. **Délier** permet de retirer cet accès.

Une fois reliée, l'application se connecte avec les paramètres suivants :

- **Hôte :** `rustfs.<nom>.forgenet.internal`
- **Port :** `9000`
- **Access Key :** valeur de `RUSTFS_ACCESS_KEY`
- **Secret Key :** valeur de `RUSTFS_SECRET_KEY`
- **Région :** `us-east-1`
- **Bucket :** nom du bucket créé dans RustFS.
- **Protocole :** S3

Configurez votre client S3 pour utiliser cette adresse plutôt que l'endpoint par défaut d'AWS.

## Console Web

Pour accéder à la console d'administration, reliez le service à un domaine depuis la page **Domaines** du dashboard.

Ouvrez ensuite le domaine configuré en ajoutant le chemin `/rustfs/console/`.

Connectez-vous avec les identifiants suivants :

- **Compte :** valeur de `RUSTFS_ACCESS_KEY`
- **Clé :** valeur de `RUSTFS_SECRET_KEY`

La console est accessible à l'adresse `/rustfs/console/`. La racine du service ne constitue pas la page d'administration.

## Persistance

Les données sont conservées dans le volume Docker nommé `rustfs_data`, monté dans le conteneur sur `/data`. Elles restent disponibles après le redémarrage du service.
