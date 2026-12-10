# Uptime Kuma

Uptime Kuma est un outil de supervision auto-hébergé qui surveille la
disponibilité des sites web et des services. Il peut envoyer des alertes
lorsqu'un service devient indisponible.

## Configuration initiale

Après avoir relié un domaine au service depuis l'écran **Domaines** de
ForgeNet, ouvrez immédiatement ce domaine dans votre navigateur.

Lors du premier accès, Uptime Kuma 2 affiche un écran de configuration
de la base de données (`/setup-database`). Vous pouvez choisir parmi
les options suivantes :

- **SQLite** : base de données stockée dans le volume `data`.
- **MariaDB intégrée** : base de données dont les données sont également
  conservées dans le volume `data`.
- **MariaDB externe** : base de données hébergée séparément et gérée
  indépendamment de ce template. Ses données ne sont pas conservées
  dans le volume `data`.

Après avoir choisi et configuré la base de données, créez le compte
administrateur.

**Important :** tant que ce compte n'existe pas, la première personne
qui accède à l'interface peut le créer. Il est donc recommandé de
configurer le compte administrateur immédiatement après avoir relié
le domaine.

## Accès

Le service `uptime-kuma` écoute sur le port `3001` en HTTP.

Vous pouvez le relier à un domaine depuis l'écran **Domaines** de ForgeNet.
Les autres applications du réseau peuvent utiliser
`http://uptime-kuma:3001`.

## Données

Le volume nommé `data`, monté sur `/app/data`, conserve la configuration
et les données d'Uptime Kuma, notamment celles de SQLite ou de la
MariaDB intégrée.

Une MariaDB externe reste indépendante du volume et doit être gérée
séparément.
