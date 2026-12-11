# Gitea

Gitea est une plateforme Git auto-hébergée permettant de gérer des dépôts de code source, de collaborer sur des projets et de suivre les modifications.

## Configuration

- **Image :** `docker.gitea.com/gitea:28.4.0-rootless`
- **Version de l'application :** `28.4.0`
- **Base de données :** SQLite, déjà configurée.
- **Port web :** `3000`.
- **Mode :** rootless.

Aucune variable obligatoire n'est nécessaire pour démarrer le service.

## Première installation

Après avoir relié le domaine au service, effectuez la configuration initiale de Gitea immédiatement. Tant que cette installation n'est pas terminée, toute personne accédant à l'adresse peut effectuer cette configuration.

1. Ouvrez l'adresse HTTPS de votre instance dans le navigateur.
2. Sur la page « Configuration initiale », conservez SQLite comme type de base de données.
3. Vérifiez le champ « Gitea Website URL » : il doit correspondre à l'adresse publique de votre instance, avec le domaine relié et le préfixe `https://`.
4. Dans la section « Paramètres de compte administrateur », située en bas de la page, renseignez les informations du compte administrateur.
5. Validez la configuration pour terminer l'installation.

Il est recommandé de créer le compte administrateur dès cette première configuration. Si aucun compte administrateur n'est défini à cette étape, le premier compte utilisateur créé devient administrateur.

## Persistance des données

Deux volumes nommés sont utilisés :

- `data` : contient la base SQLite, les dépôts Git et les autres données de l'application.
- `config` : conserve les fichiers de configuration de Gitea.

Ces volumes permettent de conserver les données et la configuration après un redémarrage ou une recréation du conteneur.

## Accès Git

L'interface web est exposée par le Marketplace sur le port HTTP `3000`. L'accès SSH Git n'est pas configuré comme point d'accès externe dans ce template.
