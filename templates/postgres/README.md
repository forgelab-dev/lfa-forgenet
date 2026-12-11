# PostgreSQL

La base de données relationnelle libre la plus répandue (version 18). À
l'installation, ForgeNet crée un utilisateur et une base qui lui appartient,
avec le mot de passe que vous saisissez ou un mot de passe tiré au hasard.

## Variables

| Variable | Rôle | Par défaut |
|---|---|---|
| `POSTGRES_USER` | Utilisateur créé à l'installation, propriétaire de la base et superutilisateur | `app` |
| `POSTGRES_DB` | Base créée à l'installation | `app` |
| `POSTGRES_PASSWORD` | Mot de passe de l'utilisateur ; s'il est laissé vide, 32 lettres et chiffres tirés au hasard, affichés une seule fois | généré |

Ces valeurs ne servent qu'à la première installation : PostgreSQL les lit
quand le volume est vide. Les changer ensuite ne change ni l'utilisateur ni
son mot de passe ; faites-le dans la base (`ALTER USER … PASSWORD …`).

## Se connecter depuis une autre application

La base n'est jamais ouverte sur Internet : elle écoute sur le port 5432 de son
conteneur (`tcp`). Pour qu'une application la joigne, reliez-la dans le
dashboard : page **Bases de données**, **Relier une application** sous cette
installation, puis choisissez l'application et le service de son fichier
Compose qui parle à la base (par exemple `web`). Seul ce service entre sur le
réseau interne de la base ; le reste de l'application ne la voit pas. La page
affiche aussi l'adresse à utiliser, et **Délier** retire l'accès.

Une fois reliée, l'application la joint à l'adresse
`postgres.<projet>.forgenet.internal`, où `<projet>` est le nom de
l'installation :

```
postgresql://app:<mot de passe>@postgres.<projet>.forgenet.internal:5432/app
```

Le mot de passe généré ne contient que des lettres et des chiffres : il se
place tel quel dans l'adresse.

## Données

Le volume `data` garde toute la base. Il est monté sur `/var/lib/postgresql`,
et les fichiers sont dans `18/docker`, comme le prévoit l'image officielle
depuis la version 18.
