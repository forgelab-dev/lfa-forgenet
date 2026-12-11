# MySQL

MySQL est un système de gestion de base de données relationnelle. Ce template
déploie MySQL 8.4 LTS avec un stockage persistant.

## Variables

| Variable | Description | Valeur initiale |
|---|---|---|
| `MYSQL_ROOT_PASSWORD` | Mot de passe du compte administrateur root | Généré automatiquement |
| `MYSQL_DATABASE` | Base de données créée à l'installation | `app` |
| `MYSQL_USER` | Compte applicatif distinct de `root` (réservé à l'administration) | `app` |
| `MYSQL_PASSWORD` | Mot de passe du compte applicatif | Généré automatiquement |

Les deux mots de passe sont générés séparément. Le compte applicatif est créé
avec les droits sur la base indiquée. Il doit utiliser un nom distinct de
`root`, qui est réservé au compte administrateur MySQL. L'image officielle
MySQL refuse le nom `root` pour `MYSQL_USER` et empêche alors le démarrage
du service.

## Connexion depuis une autre application

MySQL n'est jamais ouvert sur Internet : il écoute sur le port 3306 de son
conteneur (`tcp`). Pour qu'une application le joigne, reliez-la dans le
dashboard : page **Bases de données**, **Relier une application** sous cette
installation, puis choisissez l'application et le service de son fichier
Compose qui parle à la base (par exemple `web`). Seul ce service entre sur le
réseau interne de la base ; le reste de l'application ne la voit pas. La page
affiche aussi l'adresse à utiliser, et **Délier** retire l'accès.

Une fois reliée, l'application utilise les paramètres suivants :

- **Hôte :** `mysql.<projet>.forgenet.internal`
- **Port :** `3306`
- **Base de données :** valeur de `MYSQL_DATABASE`
- **Utilisateur :** valeur de `MYSQL_USER`
- **Mot de passe :** valeur générée pour `MYSQL_PASSWORD`

Utilisez le nom d'hôte interne, le port et les identifiants dans la configuration
de connexion de votre application. Ne partagez pas les secrets.

## Persistance des données

Les fichiers MySQL sont conservés dans le volume Docker nommé `data`, monté
dans `/var/lib/mysql`.

Les variables d'initialisation servent lors de la première création de la base,
lorsque le volume est vide. Modifier ces variables après l'initialisation ne
modifie pas automatiquement les comptes ni les mots de passe déjà enregistrés
dans MySQL.
