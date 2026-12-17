# Adminer

Adminer est une interface web légère permettant de consulter et d'administrer des bases de données depuis un navigateur. Il prend notamment en charge MySQL et PostgreSQL.

## Configuration

- **Image :** `adminer:6.3.2`
- **Version de l'application :** `6.3.2`
- **Port web :** `8080`.
- **Variables obligatoires :** aucune.
- **Identifiants :** ceux de la base de données à laquelle vous souhaitez vous connecter.

## Première connexion

1. Déployez Adminer depuis le Marketplace.
2. Reliez un domaine au service et ouvrez son adresse HTTPS.
3. Sur la page de connexion, choisissez le système de gestion de base de données (MySQL ou PostgreSQL).
4. Renseignez les informations de connexion de votre base :
   - **Serveur MySQL :** `mysql.<projet>.forgenet.internal`
   - **Serveur PostgreSQL :** `postgres.<projet>.forgenet.internal`
   - **Utilisateur :** celui défini lors du déploiement de la base.
   - **Mot de passe :** celui défini lors du déploiement de la base.
   - **Base de données :** le nom de la base à administrer.
5. Validez le formulaire pour accéder à votre base.

Remplacez `<projet>` par le nom du projet ForgeNet dans lequel se trouve la base de données. Adminer et la base doivent pouvoir communiquer sur le réseau interne ForgeNet.

## Persistance des données

Un volume nommé est utilisé :

- `plugins` : conserve les scripts des plugins personnalisés dans `/var/www/html/plugins-enabled`.

Ce volume ne contient pas les bases de données. Les données MySQL et PostgreSQL restent stockées dans les volumes de leurs services respectifs.

Le volume `plugins` permet de conserver les plugins après un redémarrage ou une recréation du conteneur.
