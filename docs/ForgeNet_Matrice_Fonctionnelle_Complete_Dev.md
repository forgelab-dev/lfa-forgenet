# ForgeNet — Matrice Fonctionnelle Complète (Backlog Dev)

**Base :** [ForgeNet_Document_de_Projet_v2.3.0.md](ForgeNet_Document_de_Projet_v2.3.0.md) — remplace/étend le §3 (Matrice des Fonctionnalités)
**Portée :** architecture à 5 modules (§2) — Core Engine, Dashboard Web, Mobile, IA, Reverse Proxy — + Écosystème
**Statut :** backlog exhaustif, sans priorisation de sprint (voir le document projet §3 pour le P0/P1/P2)
**Révision :** 18 décembre 2026, état à la v0.17.0 (alpha)

**Lecture de l'état :** une case cochée est livrée dans une version publiée, notée en italique (*v0.1.0*, *v0.2.0*…). Une case vide suivie de « *en partie* » est commencée : la note dit ce qui existe. Une case vide suivie de « *prévu : #NN* » a son ticket ouvert. Les autres cases sont à faire.

---

## Légende — Modèle Open-Core

Chaque fonctionnalité est taguée par édition, pour que la matrice serve aussi de grille de pricing produit et reste alignée avec le modèle économique du §5 du document projet.

| Tag | Édition | Description |
|---|---|---|
| 🔓 **CE** | Community Edition | Gratuit, open-source (licence permissive), self-hosted, **sans limite artificielle de conteneurs/serveurs** |
| 🏢 **EE** | Enterprise (add-on) | Fonctions avancées multi-équipe/compliance, payantes, activables sur une instance self-hosted |
| ☁️ **MC** | Managed Cloud | Hébergé par LucidForge Africa, facturé en FCFA (Mobile Money/carte) |

Le cœur du produit — déploiement, monitoring, reverse proxy, IA locale — reste **CE** par défaut : c'est la condition de crédibilité face à Coolify/Dokploy/CapRover, tous gratuits en self-host. EE et MC ne ferment jamais une fonctionnalité déjà en CE, ils ajoutent de l'échelle, du support et de la commodité.

---

## 1. Core Engine (Go, Gin/Echo, gRPC)

### 1.1 Orchestration Docker
- [ ] CRUD conteneurs (créer, démarrer, arrêter, redémarrer, supprimer, kill forcé) `🔓 CE` — *v0.1.0, en partie : lister, consulter, démarrer, arrêter, redémarrer ; création et suppression passent par les stacks Compose, pas de kill forcé*
- [x] Support Docker Compose (parsing, déploiement multi-service, dépendances entre services) `🔓 CE` — *v0.1.0 : fichier validé, stack par projet, `docker compose up` (ADR-0003)*
- [ ] Build d'image depuis Dockerfile `🔓 CE`
- [ ] Détection automatique de buildpacks (Node, Python, Go, PHP, Ruby, statique) façon Nixpacks `🔓 CE`
- [ ] Déploiement depuis Git (push-to-deploy via webhook GitHub/GitLab/Gitea) `🔓 CE`
- [ ] **Déploiements Blue-Green et Canary** avec bascule de trafic progressive et rollback automatique sur échec de health check `🔓 CE`
- [ ] Rollback vers une version précédente d'un déploiement (1 clic) `🔓 CE`
- [ ] Gestion des volumes (création, montage, snapshot) `🔓 CE`
- [ ] Gestion des réseaux Docker (isolation par projet/équipe) `🔓 CE` — *v0.1.0, en partie : un réseau par stack Compose, et le réseau `forgenet-edge` pour les seuls services publiés par un domaine (ADR-0008) ; v0.16.0 (Marketplace : relier une application à une base installée (réseau des services tcp) #123) : réseau interne dédié par base, ServiceLinkService, réconciliation des réseaux au démarrage du serveur et liaison d'une application à une base depuis le dashboard*
- [ ] Health checks configurables (HTTP, TCP, commande custom) avec auto-restart `🔓 CE` — *v0.1.0, en partie : l'état de chaque service, et ses health checks Compose, sont vérifiés à la fin du déploiement ; pas encore de redémarrage automatique*
- [x] Applications relancées après un redémarrage du serveur : politique `restart: unless-stopped` donnée aux services qui n'en précisent pas `🔓 CE` — *v0.4.1 (#70) : ajoutée par un fichier complémentaire au moment de `up`, d'après le modèle résolu par Compose ; une valeur écrite (`restart:` ou `deploy.restart_policy`) est gardée, une tâche ponctuelle (`service_completed_successfully`) n'est pas relancée ; une stack déjà en place la reçoit à son prochain déploiement ; vérifié sur un VPS : redémarrage complet, applications de nouveau en ligne sans intervention (ADR-0012)*
- [ ] Limites de ressources par conteneur (CPU, RAM, disque) et enforcement `🔓 CE`
- [x] File d'attente de déploiement (anti-conflit sur un même service) `🔓 CE` — *v0.1.0 : un déploiement à la fois, repris au redémarrage du serveur (ADR-0004)*
- [ ] Scheduler de tâches cron définies par l'utilisateur `🔓 CE`
- [ ] **Boucle GitOps** : réconciliation continue entre l'état déclaré en dépôt (manifeste ForgeNet) et l'état réel des conteneurs, avec dérive détectée et corrigée `🏢 EE`

### 1.2 Métriques & Observabilité
- [x] Collecte via `gopsutil` (CPU, RAM, disque, réseau, uptime) — hôte + par conteneur `🔓 CE` — *v0.1.0 : gopsutil pour l'hôte, statistiques du démon Docker pour les conteneurs*
- [ ] Historisation des métriques avec rétention configurable (stockage local) `🔓 CE` — *v0.1.0, en partie : la dernière heure, gardée en mémoire et perdue au redémarrage (ADR-0010) ; rétention non configurable*
- [x] Endpoint streaming WebSocket pour dashboard/mobile temps réel `🔓 CE` — *v0.1.0 : hôte, un conteneur, ou tous les conteneurs sur une liaison (ADR-0005, ADR-0010)*
- [ ] Export Prometheus / OpenTelemetry standard (interopérable avec Grafana existant) `🔓 CE`
- [ ] **Tableau de prévision de capacité** : projection d'usage CPU/RAM/disque à 30/60/90 jours, alerte avant saturation `🏢 EE`

### 1.3 API & Intégrations
- [x] API gRPC interne (dashboard ↔ core, mobile ↔ core via gateway REST/gRPC-Web) `🔓 CE` — *v0.1.0 : gRPC, et Connect/gRPC-Web pour le navigateur sur le même port que le dashboard (ADR-0006)*
- [ ] API REST publique documentée (OpenAPI 3) pour intégrations tierces `🔓 CE`
- [ ] Authentification par token API (scoped, révocable, expirable) `🔓 CE` — *v0.1.0, en partie : jetons de session expirables, révoqués à la déconnexion ; pas encore de jetons d'API créés depuis le dashboard*
- [ ] Rate limiting sur l'API publique `🔓 CE` — *v0.1.0, en partie : la connexion seulement : 10 échecs en 15 minutes par adresse et identifiant*
- [ ] Webhooks sortants (Slack, Discord, Telegram, email, SMS) `🔓 CE`
- [ ] CLI `forgenet-cli` (login, deploy, logs, status, scale) pour scripting/CI externe `🔓 CE`
- [ ] **Provider Terraform / Pulumi officiel** — gérer ForgeNet en Infrastructure-as-Code `🏢 EE`
- [ ] **Assistant de migration** : import automatique de projets depuis Coolify, CapRover, Dokploy et Portainer (lecture de leurs configs/Compose existants) `🔓 CE`

### 1.4 Sécurité & Secrets
- [ ] Intégration HashiCorp Vault (secrets de build/déploiement : tokens registry, clés API) `🔓 CE`
- [x] Chiffrement des variables d'environnement au repos `🔓 CE` — *livré en v0.11.0 (#102, sealed : chiffrement AES-256-GCM en base via FORGENET_SECRET_KEY ; valeurs d'installations du Marketplace chiffrées de la même façon depuis la v0.13.0, #116, ADR-0019).*
- [x] RBAC enforcement côté moteur (vérification systématique par appel, pas seulement côté UI) `🔓 CE` — *v0.1.0 : un même garde vérifie chaque appel gRPC, Connect et WebSocket*
- [x] Audit log horodaté de toutes les actions sensibles (start/stop/deploy/delete), attribué à un utilisateur `🔓 CE` — *v0.1.0 : conteneurs, déploiements, stacks et domaines*
- [ ] Scan de vulnérabilités des images (intégration Trivy, open-source) `🔓 CE`
- [ ] Détection de ports exposés à risque + alerte `🔓 CE`
- [ ] **Rotation automatique des secrets** (tokens registry, clés DB) avec fenêtre de grâce sans downtime `🏢 EE`
- [ ] Politiques réseau par projet (firewall applicatif, allow-list d'IP sortantes/entrantes) `🏢 EE`
- [ ] **Export de conformité** (journal d'audit signé, format exploitable pour due diligence OHADA/bancaire) `🏢 EE`

### 1.5 Backup & Restauration
- [ ] Backup planifié (bases de données + volumes) vers MinIO self-hosted `🔓 CE`
- [ ] Restauration en un clic depuis une sauvegarde donnée `🔓 CE`
- [ ] Rétention configurable (nombre de copies, durée) `🔓 CE`
- [ ] Vérification d'intégrité des backups (checksum) `🔓 CE`
- [ ] Réplication géographique des backups entre deux nœuds MinIO (DR inter-site) `☁️ MC`

### 1.6 Multi-serveur / Fleet
- [ ] Mode agent : un Core Engine par serveur, orchestré depuis un control plane `🔓 CE`
- [ ] Vue fédérée multi-serveurs `🔓 CE`
- [ ] Placement de service sur le serveur le moins chargé (bin-packing basique) `🔓 CE`
- [ ] Haute disponibilité du control plane (mode cluster, pas de SPOF) `🏢 EE`

### 1.7 Résilience Réseau & Contexte Bas-Débit
> Différenciateur direct pour la cible ouest-africaine — aucun concurrent (Coolify/Dokploy/CapRover) ne conçoit pour la connectivité intermittente.
- [ ] **Mode dégradé** : file d'attente locale des commandes/déploiements en cas de coupure, rejeu automatique au retour du réseau `🔓 CE`
- [ ] Compression et agrégation des flux de logs/metrics avant transmission (économie de bande passante) `🔓 CE` — *v0.1.0, en partie : flux WebSocket compressés (permessage-deflate) et relevé de tous les conteneurs en un message ; pas encore pour les journaux*
- [ ] Synchronisation différentielle (delta uniquement) entre agents et control plane `🔓 CE`
- [x] Mode "faible bande passante" pour le dashboard (désactive le streaming temps réel, polling espacé) `🔓 CE` — *#181 : « mode économe » de l'écran Surveillance, choix du navigateur gardé d'une visite à l'autre, relève une fois par minute ou sur demande, proposé quand la liaison se coupe souvent ; la file d'attente des commandes reste au « Mode dégradé »*

### 1.8 Intégration IA & Télémétrie
- [ ] Endpoint interne exposant logs/metrics formatés au moteur Ollama `🔓 CE`
- [ ] File d'attente des requêtes IA (éviter de saturer la machine hôte) `🔓 CE`
- [x] Télémétrie opt-in uniquement, anonymisée, désactivable à tout moment `🔓 CE` — *v0.17.0 (#109, [ADR-0017](decisions/0017-telemetrie-opt-in.md)) : désactivée par défaut, proposée par `install.sh` et la page Réglages ; un identifiant au hasard, la version et l'architecture une fois par jour, rien d'autre ; point de collecte dans [`deploy/telemetrie/`](../deploy/telemetrie/README.md), sans adresse IP*

### 1.9 Installation & Mises à jour de ForgeNet
- [x] Installation en une commande sur Debian et Ubuntu (x86_64, ARM64), serveur et Caddy en conteneurs durcis, image signée par cosign `🔓 CE` — *v0.1.0 : `deploy/install.sh` (#15)*
- [x] Annonce des nouvelles versions aux administrateurs et mise à jour en un clic depuis le dashboard `🔓 CE` — *v0.2.0 : vérification quotidienne désactivable, image épinglée par son empreinte, sauvegarde, contrôle de santé et retour arrière automatique (ADR-0011, #62) ; la même chose par `install.sh --update`*
- [x] Sauvegarde de la base et de la configuration de ForgeNet avant mise à jour, et retour à une sauvegarde `🔓 CE` — *v0.2.0 : sauvegarde avant chaque mise à jour, cinq dernières gardées dans `/opt/forgenet/sauvegardes/` ; v0.3.0 : `install.sh --restore`, et sauvegarde des 0.1.x avant leur réinstallation*
- [x] Commande `forgenet` d'administration sur le serveur (version, état, journaux, mise à jour, sauvegardes, comptes), sans `docker exec` `🔓 CE` — *v0.5.0 (#71) : `forgenet version`, `status`, `logs`, `update`, `backups`, `restore`, `user`, installée par `install.sh` et remise à niveau par `forgenet update` (ADR-0013) , et `user set-password` depuis la v0.6.0 (#72) ; à distinguer de `forgenet-cli` (§1.3), client d'API à distance*

---

## 2. Dashboard Web (React + Vite + Tailwind)

### 2.1 Marketplace / App Store
- [x] Catalogue de templates 1-click (BDD, CMS, outils devops, etc.) `🔓 CE` — *livré entre v0.12.0 et v0.17.0 (#111, #116, #112, #113, #114, #123, #115, #132 : catalogue embarqué, validation, formulaire dashboard, et templates officiels PostgreSQL, MySQL, Valkey, Gitea, Uptime Kuma, RustFS pour le stockage S3 et Adminer)*
- [ ] Soumission de template par la communauté `🔓 CE`
- [ ] Notation/avis sur les templates `🔓 CE`
- [ ] **SDK d'extension** (plugins tiers : actions custom, nouvelles intégrations, hooks de déploiement) `🔓 CE`
- [ ] Page vendeur avec suivi des revenus (commission 70/30 sur templates premium) `☁️ MC`

### 2.2 Reverse Proxy & Domain Manager
- [x] Ajout/suppression de domaines et sous-domaines par service `🔓 CE` — *v0.1.0 : écran Domaines, Caddy rechargé à chaque changement*
- [ ] Statut visible des certificats SSL (génération auto via Caddy) `🔓 CE`
- [ ] Éditeur de règles de redirection/réécriture `🔓 CE`
- [ ] Support domaines wildcard `🔓 CE`
- [ ] Load balancing visuel entre instances d'un même service `🔓 CE`
- [ ] **Environnements de preview éphémères** : URL unique auto-générée et auto-expirée par pull request `🔓 CE`

### 2.3 Gestionnaire de Fichiers & Bases de Données
- [ ] Explorateur de fichiers par conteneur/volume (upload/download/édition) `🔓 CE`
- [ ] Provisioning BDD en un clic (Postgres, MySQL, MongoDB, Redis) `🔓 CE` — *en partie : PostgreSQL (v0.14.0), MySQL (v0.15.0), Valkey compatible Redis (v0.16.0), liaison par ServiceLinkService (v0.16.0) ; MongoDB pas encore.*
- [ ] Client SQL/NoSQL intégré (requêtes, visualisation de tables) `🔓 CE`
- [ ] Backup/restore manuel ou planifié par base `🔓 CE`

### 2.4 AI SysAdmin Assistant (interface)
- [ ] Chat intégré (langage naturel, FR/EN) `🔓 CE`
- [ ] Résumé automatique des logs d'erreur d'un déploiement en échec `🔓 CE`
- [ ] Suggestions d'optimisation de ressources `🔓 CE`
- [ ] Audit de sécurité à la demande `🔓 CE`
- [ ] Historique des conversations par projet `🔓 CE`
- [ ] **Auto-remédiation suggérée en un clic** (ex : redémarrer un conteneur OOM-killed, augmenter une limite mémoire, régénérer un certificat expiré) avec action réversible et journalisée `🏢 EE`

### 2.5 Gestion d'Équipe & RBAC
- [ ] Rôles prédéfinis (Owner, Admin, Développeur, Lecture seule) `🔓 CE` — *v0.1.0, en partie : deux rôles, administrateur et membre (consultation)*
- [ ] RBAC granulaire par projet/service `🔓 CE`
- [x] Invitations par email `🔓 CE` — *v0.10.0 (#73) : page Équipe ; lien de 7 jours par e-mail, ou montré une fois à l'administrateur sans relais SMTP*
- [x] Suspendre, fermer les sessions ou supprimer un compte `🔓 CE` — *v0.11.0 (#103) : page Équipe et `forgenet user suspend|resume|delete` ; la suspension ferme sessions, jetons d'API et liens ; suppression après avoir retapé le nom ; le serveur garde toujours un administrateur actif*
- [ ] Journal d'activité par membre `🔓 CE` — *v0.1.0, en partie : journal d'audit enregistré côté serveur, pas encore d'écran*
- [ ] SSO/SAML `🏢 EE`
- [ ] **Mode multi-tenant / marque blanche** : un intégrateur/MSP héberge ForgeNet et revend des instances à ses propres clients sous sa marque `🏢 EE`

### 2.6 Monitoring & Logs
- [ ] Logs temps réel (stream WebSocket, filtrage par service/niveau) `🔓 CE` — *v0.1.0, en partie : journal d'un déploiement en direct, et journaux d'un conteneur par l'API ; pas de filtre par niveau*
- [x] Graphiques de métriques historiques (CPU/RAM/réseau/disque) `🔓 CE` — *v0.1.0 : écran Surveillance, sur 15 minutes ou une heure*
- [ ] Alertes configurables (seuils, canaux de notification) `🔓 CE`
- [x] Timeline des déploiements `🔓 CE` — *v0.1.0 : écran Déploiements, avec la frise d'états et le journal de chaque déploiement*
- [ ] **Tableau de coût & de ressources** : estimation du coût d'hébergement par projet/service, comparatif vs plans cloud tiers `☁️ MC`

### 2.7 Déploiement & CI/CD
- [ ] Connexion dépôt Git (GitHub, GitLab, Gitea) — GitHub en priorité d'implémentation `🔓 CE`
- [ ] Déploiement automatique sur push (branche configurable) `🔓 CE`
- [ ] Environnements de prévisualisation avant merge `🔓 CE`
- [ ] Historique des déploiements avec rollback en un clic `🔓 CE` — *v0.1.0, en partie : historique et redéploiement ; le retour arrière n'est pas encore implémenté*
- [ ] **Assistant d'import** : détection et migration guidée d'un projet Coolify/CapRover/Dokploy existant (parcours "quitter mon PaaS actuel" en moins de 10 minutes) `🔓 CE`

### 2.8 Facturation & Abonnement (Managed Cloud)
- [ ] Intégration **FedaPay** (Mobile Money Orange/MTN/Moov, carte, FCFA) — passerelle principale `☁️ MC`
- [ ] Intégration **Kkiapay** (Mobile Money, carte, FCFA) — passerelle de redondance, bascule automatique si FedaPay est indisponible `☁️ MC`
- [ ] Intégration **PayPal** — rail international pour la diaspora et les clients hors zone FCFA `☁️ MC`
- [ ] Couche d'abstraction paiement (un seul port `PaymentProvider`, trois adaptateurs) — ne jamais coder un prestataire en dur dans la logique de facturation `☁️ MC`
- [ ] Gestion d'abonnement (upgrade/downgrade Starter/Pro) `☁️ MC`
- [ ] Factures téléchargeables `☁️ MC`
- [ ] Page "Soutenir ForgeNet" sur `don.lucidforgeafrica.com/forgenet`, page de don commune de LucidForge Africa (GitHub Sponsors à côté ; FedaPay, Kkiapay, PayPal) — page et profil Sponsors référencés depuis `.github/FUNDING.yml` `🔓 CE`

### 2.9 Paramètres & Compte
- [ ] Profil, tokens API, préférences de notification `🔓 CE` — *v0.6.0, en partie : la page « Mon compte » montre le nom, l'adresse et le rôle du compte ; l'adresse se change depuis #100 (voir plus bas), le nom et le rôle pas encore, et les jetons API comme les notifications restent à faire*
- [x] Changer son mot de passe, dans le dashboard et en terminal (`user set-password`) `🔓 CE` — *v0.6.0 (#72) : page « Mon compte » (mot de passe actuel exigé, 8 caractères au moins), `forgenet user set-password` sur le serveur pour un mot de passe perdu ; les autres sessions et les jetons API du compte sont fermés, le changement est inscrit au journal d'audit*
- [x] Changer l'adresse e-mail d'un compte, dans le dashboard et en terminal (`user set-email`) `🔓 CE` — *v0.11.0 (#100) : page « Mon compte » (mot de passe actuel exigé), page Équipe pour un autre compte, `forgenet user set-email` ; les liens partis vers l'ancienne adresse sont annulés, un compte invité est réinvité à la nouvelle, un avis part à l'ancienne avec un relais SMTP ; le journal d'audit ne garde pas les adresses*
- [x] Envoi d'e-mails (SMTP) : lien à usage unique pour la première connexion de l'administrateur, mot de passe oublié `🔓 CE` — *v0.8.0 à v0.10.0 (#73, ADR-0014) : relais SMTP réglé par `install.sh --smtp-*`, page Réglages avec e-mail d'essai ; lien de première connexion à l'installation sans terminal (page `/acces`, `forgenet user login-link`) ; « Mot de passe oublié ? » sur l'écran de connexion, envoi en tâche de fond avec trois essais ; v0.11.0 (#102, ADR-0015) : relais réglé depuis la page Réglages sans redémarrage, après un e-mail d'essai accepté, mot de passe chiffré en base (AES-256-GCM, `FORGENET_SECRET_KEY`), envoi coupé depuis la page, `install.sh --smtp-host` et « Revenir aux réglages du serveur » rendent la main à `.env` ; v0.11.0 (#101, ADR-0016) : chaque e-mail en texte brut et en HTML aux couleurs du dashboard, logo joint par cid, aucune ressource distante*
- [ ] Thème clair/sombre `🔓 CE`
- [ ] Localisation FR/EN `🔓 CE`
- [ ] Personnalisation de marque (logo, couleurs, domaine du dashboard) pour usage marque blanche `🏢 EE`

---

## 3. Application Mobile (Flutter)

### 3.1 Tableau de Bord Santé
- [ ] Vue temps réel CPU/RAM/disque/réseau par serveur/service `🔓 CE`
- [ ] Sélecteur multi-serveurs `🔓 CE`
- [ ] Widgets personnalisables (favoris) `🔓 CE`

### 3.2 Terminal / Quick Console
- [ ] Accès terminal type SSH depuis le mobile `🔓 CE`
- [ ] Historique de commandes `🔓 CE`
- [ ] Raccourcis de commandes fréquentes `🔓 CE`

### 3.3 Notifications Push
- [ ] Alertes serveur down / haute utilisation / échec de déploiement `🔓 CE`
- [ ] Notification de succès de déploiement `🔓 CE`
- [ ] Configuration granulaire des types d'alerte `🔓 CE`
- [ ] **Résumé vocal/texte généré par l'IA locale** de l'incident en cours, envoyé en notification enrichie ("quoi, depuis quand, cause probable") `🏢 EE`

### 3.4 Contrôle à Distance d'Urgence
- [ ] Start/stop/restart d'un service depuis le mobile `🔓 CE`
- [ ] Confirmation obligatoire (biométrie/double-tap) avant action destructive en prod `🔓 CE`
- [ ] Journal des actions effectuées depuis le mobile `🔓 CE`

### 3.5 Authentification & Sessions
- [ ] Connexion biométrique / PIN `🔓 CE`
- [ ] Session multi-serveurs avec bascule rapide `🔓 CE`
- [ ] Déconnexion à distance des sessions actives `🔓 CE`

### 3.6 Mode Hors-ligne
- [ ] Cache du dernier état connu (metrics, statut services) en cas de perte de connexion `🔓 CE`
- [ ] File d'actions en attente (start/stop demandés hors-ligne, exécutés au retour du réseau, avec confirmation) `🔓 CE`

---

## 4. Moteur IA Souverain (Ollama)

- [ ] Sélection de modèle selon la tâche (Llama 3, Mistral, CodeLlama) `🔓 CE`
- [ ] Analyse de logs (détection d'anomalies, résumé d'erreurs) `🔓 CE`
- [ ] Audit sécurité automatisé (configs exposées, secrets en clair, ports ouverts) `🔓 CE`
- [ ] Assistant conversationnel sysadmin (dashboard + mobile) `🔓 CE`
- [ ] Suggestions de dimensionnement (right-sizing CPU/RAM) `🔓 CE`
- [ ] **Traitement 100 % local — zéro appel à une API IA tierce, zéro fuite de données hors du serveur du client** `🔓 CE`
- [ ] File d'attente / gestion de charge des requêtes (éviter de saturer la machine hôte) `🔓 CE`
- [ ] **Détection proactive d'anomalies** (dérive de comportement avant l'incident, pas seulement après) par apprentissage de la baseline normale par service `🏢 EE`
- [ ] Mode "incognito" strict : aucune télémétrie, aucun log de prompt conservé au-delà de la session, activable en un clic pour secteurs réglementés `🔓 CE`

---

## 5. Reverse Proxy & SSL (Caddy)

- [ ] Auto-HTTPS (Let's Encrypt) sans configuration manuelle `🔓 CE` — *v0.1.0, en partie : configuré et testé avec l'autorité locale de Caddy ; à vérifier sur un VPS public (#15)*
- [x] Génération automatique de Caddyfile à partir des règles définies dans le dashboard `🔓 CE` — *v0.1.0 : Caddyfile entier régénéré et rechargé par l'API d'administration de Caddy (ADR-0007)*
- [ ] Éditeur de configuration avancée (Caddyfile brut) pour utilisateurs experts `🔓 CE`
- [ ] Support des domaines wildcard `🔓 CE`
- [ ] Load balancing round-robin / least-connections entre instances `🔓 CE`
- [x] Redirection HTTP→HTTPS forcée par défaut `🔓 CE` — *v0.1.0 : comportement par défaut de Caddy, gardé*
- [ ] **Pare-feu applicatif (WAF) intégré** : règles anti-injection/anti-scan de base, activables par service sans dépendance tierce `🏢 EE`

---

## 6. Fonctionnalités Différenciantes — Vue d'Ensemble

Ces 8 points sont la synthèse "pitch" de la matrice : ce qu'aucun des trois concurrents directs (Coolify, Dokploy, CapRover) n'offre aujourd'hui, et qui justifie l'existence de ForgeNet plutôt qu'un fork de l'un d'eux.

| # | Fonctionnalité | Pourquoi c'est fort |
|---|---|---|
| 1 | **IA souveraine 100 % locale (Ollama)** | Diagnostic et audit sans qu'une seule ligne de log ne quitte le serveur — argument décisif pour banques/administrations |
| 2 | **Résilience bas-débit / mode dégradé** | Conçu pour la connectivité ouest-africaine réelle, pas seulement pour un datacenter européen bien connecté |
| 3 | **Assistant de migration depuis Coolify/CapRover/Dokploy** | Réduit à quelques minutes le coût de bascule depuis un concurrent — lève le principal frein à l'adoption |
| 4 | **Facturation FCFA native (FedaPay + Kkiapay), PayPal pour l'international** | Zéro friction de change ni carte bancaire internationale requise en local, et deux passerelles FCFA plutôt qu'une — une panne d'agrégateur ne bloque pas l'encaissement |
| 5 | **Mode multi-tenant / marque blanche** | Ouvre un canal de revenu B2B2X : intégrateurs et MSP locaux revendent ForgeNet sous leur marque |
| 6 | **Déploiements Blue-Green/Canary + auto-remédiation IA** | Fiabilité de niveau plateforme cloud majeure, dans un produit self-hosted gratuit en CE |
| 7 | **Stockage 100 % self-hosted (MinIO), zéro cloud tiers** | Coût prévisible, aucune dépendance à un fournisseur étranger — cohérent de bout en bout avec la promesse de souveraineté |
| 8 | **SDK de plugins + marketplace communautaire rémunérée** | Écosystème extensible dès la Community Edition, avec un vrai modèle de revenu pour les contributeurs |

---

## Notes d'usage de cette matrice

- Les cases à cocher servent de suivi de backlog brut ; le document projet (§3, §6) reste la source de vérité pour la priorisation (P0/P1/P2) et le calendrier de sprint.
- Le tag d'édition (`CE`/`EE`/`MC`) est une proposition de cadrage produit — à valider en comité avant tout engagement commercial ou communication publique de pricing.
- Toute fonctionnalité marquée `EE` ou `MC` doit avoir un chemin d'usage dégradé mais fonctionnel en `CE` : ForgeNet ne doit jamais rendre un service self-hosté inutilisable pour pousser vers le payant.
