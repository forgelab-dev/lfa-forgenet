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
3. Dans la page **Bases de données**, cliquez sur **Relier une application** sous votre base, puis choisissez l'installation d'Adminer et son service `adminer`. La page affiche l'adresse à saisir dans le champ **Serveur**.
4. Sur la page de connexion d'Adminer, choisissez le système de gestion de base de données (MySQL ou PostgreSQL).
5. Renseignez les informations de connexion de votre base :
   - **Serveur MySQL :** `mysql.<projet>.forgenet.internal`
   - **Serveur PostgreSQL :** `postgres.<projet>.forgenet.internal`
   - **Utilisateur :** celui défini lors du déploiement de la base.
   - **Mot de passe :** celui défini lors du déploiement de la base.
   - **Base de données :** le nom de la base à administrer.
6. Validez le formulaire pour accéder à votre base.

Remplacez `<projet>` par le nom de l'installation de la base. Utilisez l'adresse affichée lors de la liaison de l'application si elle diffère de ces exemples. Adminer et la base doivent pouvoir communiquer sur le réseau interne ForgeNet.

## Persistance des données

Un volume nommé est utilisé :

- `plugins` : conserve les scripts des plugins personnalisés dans `/var/www/html/plugins-enabled`.

Ce volume ne contient pas les bases de données. Les données MySQL et PostgreSQL restent stockées dans les volumes de leurs services respectifs.

Le volume `plugins` permet de conserver les plugins après un redémarrage ou une recréation du conteneur.
