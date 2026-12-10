# Gitea

Gitea est une plateforme Git auto-hébergée permettant de gérer des dépôts de code source, de collaborer sur des projets et de suivre les modifications.

## Configuration

- **Image :** `docker.gitea.com/gitea:28.4.0-rootless`
- **Base de données :** SQLite, intégrée à Gitea.
- **Port web :** `3000`.
- **Mode :** rootless.

Aucune variable obligatoire n'est nécessaire pour démarrer le service.

## Première connexion

1. Déployez Gitea depuis le Marketplace.
2. Accédez à son interface web via le domaine ou l'adresse configurée sur le port `3000`.
3. Sur la page d'inscription, créez le premier compte utilisateur.
4. Le premier compte créé devient administrateur lorsque l'installation ne possède encore aucun utilisateur.

Vous pourrez ensuite gérer les dépôts, les utilisateurs et les paramètres de l'instance depuis l'interface.

## Persistance des données

Deux volumes nommés sont utilisés :

- `data` : contient la base SQLite, les dépôts Git et les autres données de l'application.
- `config` : conserve les fichiers de configuration de Gitea.

Ces volumes permettent de conserver les données et la configuration après un redémarrage ou une recréation du conteneur.

## Accès Git

L'interface web est exposée par le Marketplace sur le port HTTP `3000`. L'accès SSH Git n'est pas configuré comme point d'accès externe dans ce template.
