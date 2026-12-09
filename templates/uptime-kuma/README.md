# Uptime Kuma

Uptime Kuma est un outil de supervision auto-hébergé qui surveille la
disponibilité des sites web et des services. Il peut envoyer des alertes
lorsqu'un service devient indisponible.

## Variables

Aucune variable n'est nécessaire à l'installation.

Lors de la première visite, créez votre compte administrateur depuis
l'interface web.

## Accès

Le service `uptime-kuma` écoute sur le port `3001` en HTTP.
Vous pouvez le relier à un domaine depuis l'écran **Domaines** de ForgeNet.
Les autres applications du réseau peuvent utiliser `http://uptime-kuma:3001`.

## Données

Le volume nommé `data`, monté sur `/app/data`, conserve la base de données,
la configuration, les moniteurs et les données de surveillance.
