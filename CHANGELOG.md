# Changelog

## [0.19.1](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.19.0...v0.19.1) (2027-01-01)


### Corrections

* **telemetrie:** ws 8.23.4 (GHSA-w7p6-25gg-jppr, GHSA-25qv-j4h4-x525) ([6f0c225](https://github.com/forgelab-dev/lfa-forgenet/commit/6f0c22532568d17d5740890f9b0ffa60608beec0))

## [0.19.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.18.0...v0.19.0) (2027-01-01)


### Fonctionnalités

* add bilingual contribution templates ([9f45669](https://github.com/forgelab-dev/lfa-forgenet/commit/9f4566975b5fb287fedf2710dc609652f3d75bcc))
* **alertes:** prévenir avant qu'un certificat HTTPS expire ([1f5fd74](https://github.com/forgelab-dev/lfa-forgenet/commit/1f5fd74fb8c5fa20f0952f5c2845f22a9282cc43))


### Corrections

* **alertes:** des seuils qui suivent la durée du certificat, et la raison d'un premier certificat jamais obtenu ([66d81e8](https://github.com/forgelab-dev/lfa-forgenet/commit/66d81e8fc1e940aaa5381d0084652959c4c6745e))
* **alertes:** vérifier plus souvent quand un certificat est court ([03be7fe](https://github.com/forgelab-dev/lfa-forgenet/commit/03be7fee49142d16bd858d8e347d3a1c0206350f))
* **web:** forcer minimatch 11.0.25 au moins (GHSA-p9q2-3w37-w9wr) ([8ca3ab9](https://github.com/forgelab-dev/lfa-forgenet/commit/8ca3ab987d34d00f33bd49892821e1ecde88e79a))
* **web:** semver 7.8.6 (GHSA-rfgr-cjwv-66j6) ([d702882](https://github.com/forgelab-dev/lfa-forgenet/commit/d70288208a4bdc9f93616f8f6a3aee61ff40f41a))


### Refactorisation

* move marketplace templates to issue 178 ([bc6b38b](https://github.com/forgelab-dev/lfa-forgenet/commit/bc6b38bd2009cbbb4d09f0e9c9d91814d732f6f6))

## [0.18.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.17.0...v0.18.0) (2026-12-26)


### Fonctionnalités

* **backup:** figer une application et garantir qu'elle repart ([9ae9a2e](https://github.com/forgelab-dev/lfa-forgenet/commit/9ae9a2e88b014bb826a71ea2cda107347a31c867)), closes [#192](https://github.com/forgelab-dev/lfa-forgenet/issues/192)
* **backup:** lancer restic dans un conteneur jetable ([5bb2329](https://github.com/forgelab-dev/lfa-forgenet/commit/5bb2329f5c42849e5cba8bbf128e5d789574fc45)), closes [#191](https://github.com/forgelab-dev/lfa-forgenet/issues/191)
* **deploy:** sudo forgenet secrets rotate ([c822f81](https://github.com/forgelab-dev/lfa-forgenet/commit/c822f81a3e531747e54a9c98a5b971ee48018e45)), closes [#209](https://github.com/forgelab-dev/lfa-forgenet/issues/209)
* **docker:** figer et libérer les conteneurs d'une stack ([f6bba37](https://github.com/forgelab-dev/lfa-forgenet/commit/f6bba37bbdb097c297649fffd0e65b0b89e799c7)), closes [#192](https://github.com/forgelab-dev/lfa-forgenet/issues/192)
* **sealed:** ouvrir avec la clé précédente pendant une rotation ([1c100fb](https://github.com/forgelab-dev/lfa-forgenet/commit/1c100fb73078c5eb1721524208c835c982d23123)), closes [#209](https://github.com/forgelab-dev/lfa-forgenet/issues/209)
* **server:** forgenet-server secrets rotate ([28fe549](https://github.com/forgelab-dev/lfa-forgenet/commit/28fe549fbab7133b84e456f2bb3776340efdd177)), closes [#209](https://github.com/forgelab-dev/lfa-forgenet/issues/209)
* **server:** libérer au démarrage les applications restées figées ([c8d8de4](https://github.com/forgelab-dev/lfa-forgenet/commit/c8d8de41e70caa3855fdebe905019769e3c4882f)), closes [#192](https://github.com/forgelab-dev/lfa-forgenet/issues/192)
* **store:** noter les pauses et leur durée maximale par application ([cb421e3](https://github.com/forgelab-dev/lfa-forgenet/commit/cb421e30c78e7eb227e1085491a6f1a7c594e09a)), closes [#192](https://github.com/forgelab-dev/lfa-forgenet/issues/192)
* **store:** rechiffrer tous les secrets en une transaction ([9401ae5](https://github.com/forgelab-dev/lfa-forgenet/commit/9401ae57017b6c1831f17e9505bed96c5e9ee934)), closes [#209](https://github.com/forgelab-dev/lfa-forgenet/issues/209)
* **web:** la description de Surveillance suit le mode économe ([c8fe804](https://github.com/forgelab-dev/lfa-forgenet/commit/c8fe80433d8abdf09ba968774d8684ba9cbdbe76))
* **web:** mode économe sur l'écran Surveillance ([b37ae4e](https://github.com/forgelab-dev/lfa-forgenet/commit/b37ae4ecdb10b627a0671d95db7630e164a4c4c8))
* **web:** proposer le mode économe quand la liaison se coupe souvent ([977b235](https://github.com/forgelab-dev/lfa-forgenet/commit/977b2351f8532f9e2f96c5d33fa018ad6a315845))
* **web:** relève espacée au lieu du direct, pour le mode économe ([030894f](https://github.com/forgelab-dev/lfa-forgenet/commit/030894fd161e326cb3ec3d586e36310eb74431c1))


### Corrections

* **auth:** ouvrir les flux de mesures gRPC aux membres ([5402811](https://github.com/forgelab-dev/lfa-forgenet/commit/5402811ee6b1350e5a6aa5e3e1ad9d43eb8ac1d0)), closes [#208](https://github.com/forgelab-dev/lfa-forgenet/issues/208)
* **backup:** durcir le profil seccomp du conteneur jetable ([003e203](https://github.com/forgelab-dev/lfa-forgenet/commit/003e20324a5d563f6e9d8263290f1fc0d3fffdd7))
* **backup:** libérer toute l'application quand une pause échoue en route ([afe575f](https://github.com/forgelab-dev/lfa-forgenet/commit/afe575f0f831d14b33c8c030597e7d271d4ff182))
* **backup:** pas de pause défaite par un arrêt ou une libération concurrents ([9057302](https://github.com/forgelab-dev/lfa-forgenet/commit/9057302e848a9b6107f864bf1e9e237634959086))
* **backup:** relancer la libération en arrière-plan après une reprise ratée ([db7cea1](https://github.com/forgelab-dev/lfa-forgenet/commit/db7cea1c77d1e4b53e7410deab508aa2691f2ce0))
* **install:** reprendre une rotation arrêtée avant la nouvelle clé ([acb9c51](https://github.com/forgelab-dev/lfa-forgenet/commit/acb9c511d488f9890130057f85d38cb50e62cd3b))
* **web:** « 1 conteneur actif », pas « 1 conteneurs actifs » ([b0cfe8a](https://github.com/forgelab-dev/lfa-forgenet/commit/b0cfe8a0e6d42da1487be8e5d335e7ab174ce893))
* **web:** une relève du mode économe abandonne au bout de 30 s ([2d88a80](https://github.com/forgelab-dev/lfa-forgenet/commit/2d88a80cfab9bf1a56a576f043ea29a49eeb7d8e))


### Refactorisation

* **auth:** un tableau unique des niveaux d'accès ([07bcb21](https://github.com/forgelab-dev/lfa-forgenet/commit/07bcb21fcd5fd9b7928056c34e38781cbfe8a4c0)), closes [#208](https://github.com/forgelab-dev/lfa-forgenet/issues/208)
* **update:** adresses de GitHub et image officielle réglables à la construction ([db897d8](https://github.com/forgelab-dev/lfa-forgenet/commit/db897d8363cc9b5009136c3678be59467de41092))

## [0.17.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.16.0...v0.17.0) (2026-12-17)


### Fonctionnalités

* **api:** TelemetryService pour la page Réglages ([0dbf0ad](https://github.com/forgelab-dev/lfa-forgenet/commit/0dbf0adab69fd0088ae5db7be45c80b4bccd0eb3)), closes [#109](https://github.com/forgelab-dev/lfa-forgenet/issues/109)
* **deploy:** install.sh propose les statistiques d'usage (ADR-0017) ([797de38](https://github.com/forgelab-dev/lfa-forgenet/commit/797de38bab45cd7c42110b72093b110312815e74))
* **deploy:** point de collecte des statistiques d'usage (ADR-0017) ([2092f0d](https://github.com/forgelab-dev/lfa-forgenet/commit/2092f0ddc8d460f2a3354416de09ef4717b784f6)), closes [#109](https://github.com/forgelab-dev/lfa-forgenet/issues/109)
* **server:** télémétrie branchée, commande forgenet-server telemetry ([7bbeeb8](https://github.com/forgelab-dev/lfa-forgenet/commit/7bbeeb8a9a141e0d7b83616bbb28823db4f69048)), closes [#109](https://github.com/forgelab-dev/lfa-forgenet/issues/109)
* **store:** réglage de la télémétrie opt-in ([3b13bab](https://github.com/forgelab-dev/lfa-forgenet/commit/3b13bab4ac01d2735094528d7afdfdfa701eafd5)), closes [#109](https://github.com/forgelab-dev/lfa-forgenet/issues/109)
* **telemetrie:** message quotidien et demande d'effacement ([36b2243](https://github.com/forgelab-dev/lfa-forgenet/commit/36b2243f9b7477d2cb383bcce4af15ceb427fa6d)), closes [#109](https://github.com/forgelab-dev/lfa-forgenet/issues/109)
* **templates:** add Adminer template ([8339b1c](https://github.com/forgelab-dev/lfa-forgenet/commit/8339b1cfadbe7cb9e7cb8ba724bdbb65e15ebc80))
* **templates:** add RustFS template ([d508f78](https://github.com/forgelab-dev/lfa-forgenet/commit/d508f78318d9acf0ba4e7e29e249a1b023c6f5ae))
* **web:** les statistiques d'usage dans Réglages ([d8aea44](https://github.com/forgelab-dev/lfa-forgenet/commit/d8aea441e5471c508fd191e0b9c7419392869a8e)), closes [#109](https://github.com/forgelab-dev/lfa-forgenet/issues/109)


### Corrections

* **templates:** address RustFS review feedback ([5ffccc0](https://github.com/forgelab-dev/lfa-forgenet/commit/5ffccc08b20537d14d3bba5c7c8c9c7d7323abff))
* **web:** ne plus annoncer de taille sur une réponse 412 compressée ([fbe75a2](https://github.com/forgelab-dev/lfa-forgenet/commit/fbe75a2c5cf3cee38a46777260caf07eefcd073c))


### Performances

* **web:** servir le JavaScript et le CSS du dashboard compressés ([bc3938f](https://github.com/forgelab-dev/lfa-forgenet/commit/bc3938f34ce70becb30fe3dc4051a18fd302f65f))


### Refactorisation

* **deploy:** contrôle d'une sauvegarde sans « A && B || C » ([4e14502](https://github.com/forgelab-dev/lfa-forgenet/commit/4e14502defb759a78300e564666e9de96b2c3a72))
* **deploy:** une seule fonction pour savoir si un terminal répond ([5fde63b](https://github.com/forgelab-dev/lfa-forgenet/commit/5fde63b26d91464ff09d54d4c743592f5e6c389f))
* **web:** une ligne de réglage partagée entre les sections ([4ed42d0](https://github.com/forgelab-dev/lfa-forgenet/commit/4ed42d05eea83202a8bfc7f430ca648462398b7f))

## [0.16.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.15.0...v0.16.0) (2026-12-11)


### Fonctionnalités

* **api:** ServiceLinkService pour relier une application à une base ([ed27838](https://github.com/forgelab-dev/lfa-forgenet/commit/ed278389872dffadb1c6d772e4ec10e8bdb0b7d3))
* **deploy:** brancher la base sur son réseau des services ([3c6b016](https://github.com/forgelab-dev/lfa-forgenet/commit/3c6b016454b2f319d458edc9ac957c90a1e78acd)), closes [#123](https://github.com/forgelab-dev/lfa-forgenet/issues/123)
* **docker:** réseau interne, retrait et liste des réseaux de ForgeNet ([e360d0e](https://github.com/forgelab-dev/lfa-forgenet/commit/e360d0e977c344f73efa2bf9ec63c54253103f78)), closes [#123](https://github.com/forgelab-dev/lfa-forgenet/issues/123)
* **marketplace:** transmettre les ports tcp du manifeste à l'installation ([6ba31cc](https://github.com/forgelab-dev/lfa-forgenet/commit/6ba31cc7356e0c4a518e3445688de79d4f3722d8)), closes [#123](https://github.com/forgelab-dev/lfa-forgenet/issues/123)
* **server:** réconcilier les réseaux des services au démarrage ([8771681](https://github.com/forgelab-dev/lfa-forgenet/commit/87716817942c1c27a20b7a81781b52e77fd7545d)), closes [#123](https://github.com/forgelab-dev/lfa-forgenet/issues/123)
* **servicenet:** relier le service d'une application à une base ([f8c52d6](https://github.com/forgelab-dev/lfa-forgenet/commit/f8c52d62ad7800a5f998580e18db891d3ad25332))
* **servicenet:** réseau interne des services d'une base ([175ca98](https://github.com/forgelab-dev/lfa-forgenet/commit/175ca98637e7a41a9f12059c116c53d6b34cd667)), closes [#123](https://github.com/forgelab-dev/lfa-forgenet/issues/123)
* **store:** garder les applications reliées à une base ([57b0e80](https://github.com/forgelab-dev/lfa-forgenet/commit/57b0e80dadff6f0ac38a3e92557063bfc6a5a880))
* **store:** garder les services tcp d'une installation du Marketplace ([1610e95](https://github.com/forgelab-dev/lfa-forgenet/commit/1610e9517032cc36828dfebfc9d5f0c7a1cf85dd)), closes [#123](https://github.com/forgelab-dev/lfa-forgenet/issues/123)
* **templates:** add Gitea template ([5328fcc](https://github.com/forgelab-dev/lfa-forgenet/commit/5328fccbf68423362623b88aa90ecc2b1906e2e1))
* **templates:** add Uptime Kuma template ([8979092](https://github.com/forgelab-dev/lfa-forgenet/commit/8979092b382a94c1a0a986fd8918b8fa89d452ee))
* **templates:** add Valkey template ([450ccd4](https://github.com/forgelab-dev/lfa-forgenet/commit/450ccd4d445c11db96392112f7cde696dcca78b5))
* **web:** relier une application à une base depuis le dashboard ([a56b047](https://github.com/forgelab-dev/lfa-forgenet/commit/a56b0471c891d0e2962af8f1fba6ce7446c297a0))


### Corrections

* **templates:** address Gitea review feedback ([de460e1](https://github.com/forgelab-dev/lfa-forgenet/commit/de460e1a2a0ac4e5073a70c5810630fde287ac55))
* **templates:** clarify Uptime Kuma setup ([78178b9](https://github.com/forgelab-dev/lfa-forgenet/commit/78178b9b67a4a4ac1fed82384698fd100194c68f))

## [0.15.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.14.0...v0.15.0) (2026-12-07)


### Fonctionnalités

* **templates:** add MySQL marketplace template ([f777e7b](https://github.com/forgelab-dev/lfa-forgenet/commit/f777e7bd7bcc0089a3f6491f56c86700e841dc56))


### Corrections

* **templates:** clarify MySQL application user ([009e8e3](https://github.com/forgelab-dev/lfa-forgenet/commit/009e8e39306141082a3e4d73eba5f8ab6758a8b1))

## [0.14.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.13.0...v0.14.0) (2026-11-30)


### Fonctionnalités

* **templates:** template PostgreSQL du Marketplace ([572c237](https://github.com/forgelab-dev/lfa-forgenet/commit/572c237612c8e7d0b173dca6a49e1e776a83f6fb)), closes [#112](https://github.com/forgelab-dev/lfa-forgenet/issues/112)

## [0.13.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.12.0...v0.13.0) (2026-11-24)


### Fonctionnalités

* **api:** contrat d'installation d'un template ([3017780](https://github.com/forgelab-dev/lfa-forgenet/commit/3017780d883d432a492002e3d017ef77c68da076)), closes [#116](https://github.com/forgelab-dev/lfa-forgenet/issues/116)
* **api:** contrat MarketplaceService ([7aec342](https://github.com/forgelab-dev/lfa-forgenet/commit/7aec342d0ce6248936adeb52293d77e26fa4fdae)), closes [#116](https://github.com/forgelab-dev/lfa-forgenet/issues/116)
* **compose:** passer les valeurs d'une installation à la commande ([0fb2523](https://github.com/forgelab-dev/lfa-forgenet/commit/0fb252373f10537d3c2f065a36f11ee905d331ac)), closes [#116](https://github.com/forgelab-dev/lfa-forgenet/issues/116)
* **deploy:** déployer avec les valeurs d'une installation ([d48713a](https://github.com/forgelab-dev/lfa-forgenet/commit/d48713a48e2544565fcfbe495cff86f36c3fa8f8)), closes [#116](https://github.com/forgelab-dev/lfa-forgenet/issues/116)
* **marketplace:** catalogue lu au démarrage du serveur ([3721f0f](https://github.com/forgelab-dev/lfa-forgenet/commit/3721f0fff2b118ca281e33fde0c6490ff81f731c)), closes [#116](https://github.com/forgelab-dev/lfa-forgenet/issues/116)
* **marketplace:** installer un template depuis l'API ([03295c7](https://github.com/forgelab-dev/lfa-forgenet/commit/03295c7f2e34306ecfccc33fb95ed0ae86c5a700)), closes [#116](https://github.com/forgelab-dev/lfa-forgenet/issues/116)
* **marketplace:** vérifier et compléter les valeurs d'une installation ([732cd78](https://github.com/forgelab-dev/lfa-forgenet/commit/732cd7877048c53db41497c7ae386741c995a398)), closes [#116](https://github.com/forgelab-dev/lfa-forgenet/issues/116)
* **server:** servir l'API du Marketplace ([1f9c891](https://github.com/forgelab-dev/lfa-forgenet/commit/1f9c891e9df821458e84e80b6df9f02bd6a041dd)), closes [#116](https://github.com/forgelab-dev/lfa-forgenet/issues/116)
* **store:** garder le template et les valeurs d'un déploiement ([6c0551f](https://github.com/forgelab-dev/lfa-forgenet/commit/6c0551f4ef8244afb246d4460178a0189cf2ea22)), closes [#116](https://github.com/forgelab-dev/lfa-forgenet/issues/116)
* **web:** client et règles du formulaire du Marketplace ([f02888d](https://github.com/forgelab-dev/lfa-forgenet/commit/f02888d3b65935fbf107737445aa6e376beed092)), closes [#116](https://github.com/forgelab-dev/lfa-forgenet/issues/116)
* **web:** installer un template depuis la page Marketplace ([7c91703](https://github.com/forgelab-dev/lfa-forgenet/commit/7c91703f4b6e98775885a47c72ff4327e9911c7a)), closes [#116](https://github.com/forgelab-dev/lfa-forgenet/issues/116)
* **web:** nommer le template installé dans Déploiements ([aa5a4f3](https://github.com/forgelab-dev/lfa-forgenet/commit/aa5a4f3f93b38b6af32a88d1035bd9510ffd3108)), closes [#116](https://github.com/forgelab-dev/lfa-forgenet/issues/116)

## [0.12.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.11.1...v0.12.0) (2026-11-23)


### Fonctionnalités

* **templates:** catalogue embarqué, template d'exemple et guide ([fe02ef0](https://github.com/forgelab-dev/lfa-forgenet/commit/fe02ef0b297836ae9113f2384722670cef2bb724)), closes [#111](https://github.com/forgelab-dev/lfa-forgenet/issues/111)
* **templates:** vérifier le format des templates du Marketplace ([3652878](https://github.com/forgelab-dev/lfa-forgenet/commit/3652878ac401f6cbb79d65b3e3b02804fa417d73)), closes [#111](https://github.com/forgelab-dev/lfa-forgenet/issues/111)

## [0.11.1](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.11.0...v0.11.1) (2026-11-21)


### Corrections

* **mail:** dire comment obtenir la clé des secrets qui manque ([72ed6ae](https://github.com/forgelab-dev/lfa-forgenet/commit/72ed6aeb9b3869c2a8938b684e9a735ecd34aa12))
* **server:** un argument inconnu ne démarre plus le serveur ([880f3c4](https://github.com/forgelab-dev/lfa-forgenet/commit/880f3c4e668d5d2f256e1854252ad017f15ce072))

## [0.11.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.10.0...v0.11.0) (2026-11-20)


### Fonctionnalités

* **auth:** changer l'adresse de son compte ou d'un autre compte ([de8bfd5](https://github.com/forgelab-dev/lfa-forgenet/commit/de8bfd507cba7dc10cb9f2957dad02792c40cc69)), closes [#100](https://github.com/forgelab-dev/lfa-forgenet/issues/100)
* **auth:** suspendre, réactiver, fermer les sessions, supprimer un compte ([cb707ce](https://github.com/forgelab-dev/lfa-forgenet/commit/cb707ce6eb28eace9fe9795a3baaf44d602b8198)), closes [#103](https://github.com/forgelab-dev/lfa-forgenet/issues/103)
* **cli:** forgenet user set-email ([aa31013](https://github.com/forgelab-dev/lfa-forgenet/commit/aa3101389f0c131259a00fba514546431b6fe0c8)), closes [#100](https://github.com/forgelab-dev/lfa-forgenet/issues/100)
* **cli:** forgenet user suspend, resume et delete ([8d569ee](https://github.com/forgelab-dev/lfa-forgenet/commit/8d569ee4d1a03056315f4a3205e0a7906e6efa68)), closes [#103](https://github.com/forgelab-dev/lfa-forgenet/issues/103)
* **cli:** forgenet-server mail reset, et user lit les réglages en base ([e32003e](https://github.com/forgelab-dev/lfa-forgenet/commit/e32003e654171cd7966d670beaf544520e81bb1b)), closes [#102](https://github.com/forgelab-dev/lfa-forgenet/issues/102)
* **deploy:** clé des secrets, et --smtp-host qui l'emporte ([1f33bda](https://github.com/forgelab-dev/lfa-forgenet/commit/1f33bda700803a79a740ca4c1f321c14b86ef0bb)), closes [#102](https://github.com/forgelab-dev/lfa-forgenet/issues/102)
* **grpc:** ChangeEmail et UpdateMemberEmail ([86fe572](https://github.com/forgelab-dev/lfa-forgenet/commit/86fe57260a3b875fe10fc5ddc1a1aefc97dc9b13)), closes [#100](https://github.com/forgelab-dev/lfa-forgenet/issues/100)
* **grpc:** régler le relais SMTP depuis le dashboard ([0fd18dd](https://github.com/forgelab-dev/lfa-forgenet/commit/0fd18ddeac3e51369f6d7928f57953ee69b83312)), closes [#102](https://github.com/forgelab-dev/lfa-forgenet/issues/102)
* **grpc:** TeamService, suspendre, réactiver, fermer les sessions, supprimer ([dfb9199](https://github.com/forgelab-dev/lfa-forgenet/commit/dfb9199431aaf8dd3fa10ba4f79a66a67c1e4bc2)), closes [#103](https://github.com/forgelab-dev/lfa-forgenet/issues/103)
* **mail:** e-mails en deux versions, texte et HTML ([a59589b](https://github.com/forgelab-dev/lfa-forgenet/commit/a59589bc4f5c9b64c3a3077e04957854245dd91b)), closes [#101](https://github.com/forgelab-dev/lfa-forgenet/issues/101)
* **mail:** relais réglable à chaud, base puis .env ([df5ed78](https://github.com/forgelab-dev/lfa-forgenet/commit/df5ed7848b7bccd5286168bbca7b5729d72693f3)), closes [#102](https://github.com/forgelab-dev/lfa-forgenet/issues/102)
* **sealed:** chiffrer en base les secrets du dashboard ([32bf4e7](https://github.com/forgelab-dev/lfa-forgenet/commit/32bf4e7542026100b820fc8ce7f1d6f405b98049)), closes [#102](https://github.com/forgelab-dev/lfa-forgenet/issues/102)
* **store:** changer l'adresse e-mail d'un compte ([354fc49](https://github.com/forgelab-dev/lfa-forgenet/commit/354fc498df8d2e7f55e430dd59b07edebe6f2554)), closes [#100](https://github.com/forgelab-dev/lfa-forgenet/issues/100)
* **store:** réglages du relais SMTP en base ([9625e94](https://github.com/forgelab-dev/lfa-forgenet/commit/9625e94c3e946fb3da7693ecc063525b25476e52)), closes [#102](https://github.com/forgelab-dev/lfa-forgenet/issues/102)
* **store:** suspendre et supprimer un compte sans perdre le dernier admin ([9df04c4](https://github.com/forgelab-dev/lfa-forgenet/commit/9df04c4e7db2db5997850ff8ad47432313a50d04)), closes [#103](https://github.com/forgelab-dev/lfa-forgenet/issues/103)
* **web:** actions sur les comptes dans la page Équipe ([2f53095](https://github.com/forgelab-dev/lfa-forgenet/commit/2f53095b054f735928b0167729c07bf8d34fe4c7)), closes [#103](https://github.com/forgelab-dev/lfa-forgenet/issues/103)
* **web:** changer d'adresse depuis les pages Compte et Équipe ([bdbb342](https://github.com/forgelab-dev/lfa-forgenet/commit/bdbb3429388afd2fdc99cbf8f2ff126d6c99138e)), closes [#100](https://github.com/forgelab-dev/lfa-forgenet/issues/100)
* **web:** régler le relais SMTP depuis la page Réglages ([639e675](https://github.com/forgelab-dev/lfa-forgenet/commit/639e67589a01a3e47d40fb405506bd2b37aa32c4)), closes [#102](https://github.com/forgelab-dev/lfa-forgenet/issues/102)


### Corrections

* **cli:** login-link ne dit plus qu'un compte attend son mot de passe ([d250629](https://github.com/forgelab-dev/lfa-forgenet/commit/d2506294c0828179b38b06770397cfa75f13ef17)), closes [#100](https://github.com/forgelab-dev/lfa-forgenet/issues/100)


### Refactorisation

* **web:** « Changer » à côté de l'adresse dans la page Équipe ([d2d0cb0](https://github.com/forgelab-dev/lfa-forgenet/commit/d2d0cb0bacf47fca8f9d4102212fb51b777e02a3)), closes [#100](https://github.com/forgelab-dev/lfa-forgenet/issues/100)

## [0.10.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.9.0...v0.10.0) (2026-11-18)


### Fonctionnalités

* **grpc:** mot de passe oublié, GetLoginOptions et RequestPasswordReset ([892b047](https://github.com/forgelab-dev/lfa-forgenet/commit/892b047f9b645ecb586e5e03a24a04294912a03b)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)
* **grpc:** TeamService, membres et invitations ([72a6629](https://github.com/forgelab-dev/lfa-forgenet/commit/72a6629aeed56eaebc64444cacc95ab695aa0ca7)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)
* **mail:** e-mail d'invitation d'un membre ([3d0f7e2](https://github.com/forgelab-dev/lfa-forgenet/commit/3d0f7e26d87b6fed113cb87e9e06863007b46300))
* **mail:** file d'envoi en tâche de fond, trois essais espacés ([2b8ebef](https://github.com/forgelab-dev/lfa-forgenet/commit/2b8ebef445cad0e16541177ac691da1fdd06f443)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)
* **web:** « Mot de passe oublié ? » sur l'écran de connexion ([ef5e1ab](https://github.com/forgelab-dev/lfa-forgenet/commit/ef5e1ab932ba13bbb2e9a8326c404dca57970357)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)
* **web:** page Équipe, membres et invitations ([ee0e364](https://github.com/forgelab-dev/lfa-forgenet/commit/ee0e364716b33004e5d5242370e710c239bd0a81)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)


### Corrections

* **deploy:** Cancel rend la main une fois le projet libéré ([1e23f7f](https://github.com/forgelab-dev/lfa-forgenet/commit/1e23f7f4ad8b37a7bedda5ee6fd07f47ca5caaed))

## [0.9.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.8.0...v0.9.0) (2026-11-18)


### Fonctionnalités

* **auth:** comptes sans mot de passe et liens d'accès ([3452413](https://github.com/forgelab-dev/lfa-forgenet/commit/3452413956b5e30ec15de5e6133ae68c70b4bb16)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)
* **cli:** user create --no-password et user login-link ([b214ab0](https://github.com/forgelab-dev/lfa-forgenet/commit/b214ab03c91d4e6396f3b9f964790b4878a9fb09)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)
* **grpc:** InspectAccessLink et RedeemAccessLink, publics ([7ae2e6e](https://github.com/forgelab-dev/lfa-forgenet/commit/7ae2e6ec922202d62f40ed7aa0a841050f194e67)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)
* **install:** lien de première connexion au lieu d'admin-password ([06f9a6f](https://github.com/forgelab-dev/lfa-forgenet/commit/06f9a6f0acdf6c5e35550f83f71d761dfbabb89d)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)
* **store:** table action_tokens des liens à usage unique ([44feb80](https://github.com/forgelab-dev/lfa-forgenet/commit/44feb80b113abfb1eb3e8fc73317352311d2298e)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)
* **web:** page /acces pour choisir son mot de passe par un lien ([d4e5ce9](https://github.com/forgelab-dev/lfa-forgenet/commit/d4e5ce9f052e370f5f406d6eb562c41a0334d372)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)

## [0.8.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.7.0...v0.8.0) (2026-11-18)


### Fonctionnalités

* **api:** MailService, état de l'envoi et e-mail d'essai ([25365d8](https://github.com/forgelab-dev/lfa-forgenet/commit/25365d8ec72dfb0f408d75936b2784d46d5dadf7)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)
* **config:** section smtp pour l'envoi d'e-mails ([eb6d3fe](https://github.com/forgelab-dev/lfa-forgenet/commit/eb6d3feef0069ed1bbaea5c55f32a0b0b2f52fd4)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)
* **grpc:** servir MailService aux administrateurs ([f6fe26e](https://github.com/forgelab-dev/lfa-forgenet/commit/f6fe26e0105059bc6fdcf324e4bf7247af6b1738)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)
* **install:** options --smtp-* pour le relais d'e-mails ([7fa6990](https://github.com/forgelab-dev/lfa-forgenet/commit/7fa6990d051cdb9bc154f8fe4866ce31c881bede)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)
* **mail:** envoi par relais SMTP, bibliothèque standard seule ([9dcbe59](https://github.com/forgelab-dev/lfa-forgenet/commit/9dcbe592352df43d6a184b43a0bdcfe05e317628)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)
* **web:** page Réglages, état de l'envoi et e-mail d'essai ([9010148](https://github.com/forgelab-dev/lfa-forgenet/commit/901014812ec4f62e19bcd6c5ca4599ee6ba975fc)), closes [#73](https://github.com/forgelab-dev/lfa-forgenet/issues/73)

## [0.7.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.6.0...v0.7.0) (2026-11-18)


### Fonctionnalités

* **api:** Container.system pour les conteneurs de ForgeNet ([f7042f4](https://github.com/forgelab-dev/lfa-forgenet/commit/f7042f43592cf46c864a07220b636fb350b2a53f)), closes [#74](https://github.com/forgelab-dev/lfa-forgenet/issues/74)
* **deploy:** étiqueter le serveur et Caddy comme conteneurs de ForgeNet ([9456ba0](https://github.com/forgelab-dev/lfa-forgenet/commit/9456ba024249ef5beabdd4838a0e900d7c692802)), closes [#74](https://github.com/forgelab-dev/lfa-forgenet/issues/74)
* **orchestrator:** reconnaître l'étiquette forgenet.system ([69a10af](https://github.com/forgelab-dev/lfa-forgenet/commit/69a10af510d993d959a0bfbee5d0dd6c4330e0f6)), closes [#74](https://github.com/forgelab-dev/lfa-forgenet/issues/74)


### Corrections

* **web:** « Vérifier les mises à jour » sur sa propre ligne ([cc77021](https://github.com/forgelab-dev/lfa-forgenet/commit/cc7702193767d81d1aaec562c5ece2bb35562af8)), closes [#74](https://github.com/forgelab-dev/lfa-forgenet/issues/74)
* **web:** compter les conteneurs de ForgeNet à part des applications ([20160cc](https://github.com/forgelab-dev/lfa-forgenet/commit/20160cc49aad58ee5e66714a2cb27ff825914e14)), closes [#74](https://github.com/forgelab-dev/lfa-forgenet/issues/74)
* **web:** relire l'état des mises à jour à la fin du suivi ([72a9e99](https://github.com/forgelab-dev/lfa-forgenet/commit/72a9e99e415212c39e7df08afdc6b850d73696c5)), closes [#74](https://github.com/forgelab-dev/lfa-forgenet/issues/74)

## [0.6.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.5.0...v0.6.0) (2026-11-18)


### Fonctionnalités

* **api:** ChangePassword dans AuthService ([8279c7b](https://github.com/forgelab-dev/lfa-forgenet/commit/8279c7b737175e3eb040a148a0a86524923b664e)), closes [#72](https://github.com/forgelab-dev/lfa-forgenet/issues/72)
* **auth:** changer ou réinitialiser un mot de passe ([9b261e9](https://github.com/forgelab-dev/lfa-forgenet/commit/9b261e9b2381a0ccc6912a693caec2737a8b654a)), closes [#72](https://github.com/forgelab-dev/lfa-forgenet/issues/72)
* **cli:** forgenet-server user set-password ([8300a76](https://github.com/forgelab-dev/lfa-forgenet/commit/8300a764b951fca3274b4aa45891174aa75e1e86)), closes [#72](https://github.com/forgelab-dev/lfa-forgenet/issues/72)
* **grpc:** servir ChangePassword aux membres connectés ([b53b4cc](https://github.com/forgelab-dev/lfa-forgenet/commit/b53b4cc7be07bec6801f4787c7602456a68958a8)), closes [#72](https://github.com/forgelab-dev/lfa-forgenet/issues/72)
* **store:** SetPassword change l'empreinte et ferme les sessions ([5acb2eb](https://github.com/forgelab-dev/lfa-forgenet/commit/5acb2eb70c4e81bf07363058ea1247d7954d1665)), closes [#72](https://github.com/forgelab-dev/lfa-forgenet/issues/72)
* **web:** page « Mon compte » et changement de mot de passe ([fe88c27](https://github.com/forgelab-dev/lfa-forgenet/commit/fe88c2791db7a594c713c7921933827607f05233)), closes [#72](https://github.com/forgelab-dev/lfa-forgenet/issues/72)


### Corrections

* **install:** ne plus faire supprimer le mot de passe avant de l'avoir changé ([1123c7c](https://github.com/forgelab-dev/lfa-forgenet/commit/1123c7c2bf56aabcb676132a61e1babf11fe4012)), closes [#72](https://github.com/forgelab-dev/lfa-forgenet/issues/72)
* **web:** case et commande de secours lisibles sur la page du compte ([8d80a00](https://github.com/forgelab-dev/lfa-forgenet/commit/8d80a00baa62838504d4ee08d5bb4aa809fd2514)), closes [#72](https://github.com/forgelab-dev/lfa-forgenet/issues/72)

## [0.5.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.4.1...v0.5.0) (2026-11-16)


### Fonctionnalités

* **deploy:** commande forgenet d'administration sur le serveur ([256f014](https://github.com/forgelab-dev/lfa-forgenet/commit/256f014d08fb8c828c11285aa92430fa0fdbe034)), closes [#71](https://github.com/forgelab-dev/lfa-forgenet/issues/71)


### Corrections

* **version:** afficher la vraie date de compilation ([0ff83e0](https://github.com/forgelab-dev/lfa-forgenet/commit/0ff83e09c2063e2cf0b818983c517d0e2c45c859)), closes [#71](https://github.com/forgelab-dev/lfa-forgenet/issues/71)

## [0.4.1](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.4.0...v0.4.1) (2026-11-16)


### Corrections

* **compose:** relancer les applications après un redémarrage du serveur ([50f19f8](https://github.com/forgelab-dev/lfa-forgenet/commit/50f19f86d25a24ab0744e9d16bbd3edb0f3446a8)), closes [#70](https://github.com/forgelab-dev/lfa-forgenet/issues/70)

## [0.4.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.3.0...v0.4.0) (2026-11-14)


### Fonctionnalités

* **web:** logo ForgeNet, l'enclume ([f23e6fd](https://github.com/forgelab-dev/lfa-forgenet/commit/f23e6fd33dd33a6fd875fa2da19bfa2d98a887c5))

## [0.3.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.2.0...v0.3.0) (2026-11-14)


### Fonctionnalités

* **deploy:** sauvegarder les 0.1.x avant réinstallation, et --restore ([2da6ee4](https://github.com/forgelab-dev/lfa-forgenet/commit/2da6ee4bbef59a0bed34e619de4ee550dbd74eeb))

## [0.2.0](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.1.1...v0.2.0) (2026-11-14)


### Fonctionnalités

* **api:** contrat UpdateService ([fd10501](https://github.com/forgelab-dev/lfa-forgenet/commit/fd105015d594ce3604dc4e80a9d0c9b24f6cc3f7)), closes [#62](https://github.com/forgelab-dev/lfa-forgenet/issues/62)
* **deploy:** install.sh --update et image épinglée par empreinte ([271a077](https://github.com/forgelab-dev/lfa-forgenet/commit/271a077a52e500bbaa69bf7f37c082db9b7e04ae)), closes [#62](https://github.com/forgelab-dev/lfa-forgenet/issues/62)
* **update:** annonce des versions et mise à jour par l'API ([5063a9b](https://github.com/forgelab-dev/lfa-forgenet/commit/5063a9b5a4f53528ef1a78b02a9092337c3764a7)), closes [#62](https://github.com/forgelab-dev/lfa-forgenet/issues/62)
* **update:** moteur de mise à jour et sous-commandes ([f1533ea](https://github.com/forgelab-dev/lfa-forgenet/commit/f1533ea1391fa31a885d7ad7e36f146d287a7ac8)), closes [#62](https://github.com/forgelab-dev/lfa-forgenet/issues/62)
* **web:** bandeau de mise à jour du dashboard ([e2067b2](https://github.com/forgelab-dev/lfa-forgenet/commit/e2067b2f409176ff2925a7945f47bff902465005)), closes [#62](https://github.com/forgelab-dev/lfa-forgenet/issues/62)


### Corrections

* **update:** reprendre un verrou abandonné ([be33730](https://github.com/forgelab-dev/lfa-forgenet/commit/be337307a82241cfe948b3ec52947f833f66d772)), closes [#62](https://github.com/forgelab-dev/lfa-forgenet/issues/62)

## [0.1.1](https://github.com/forgelab-dev/lfa-forgenet/compare/v0.1.0...v0.1.1) (2026-11-14)


### Corrections

* **web:** un nom d'image long n'élargit plus le tableau ([b5a948b](https://github.com/forgelab-dev/lfa-forgenet/commit/b5a948b6bdb5330089053f92f6fd3d7fde4793b5))

## 0.1.0 (2026-11-14)

Première version publiée de ForgeNet, en **alpha** : à essayer sur un serveur de test, pas encore en production. L'installation, ce que fait cette version et ce qui manque sont décrits dans le [README](https://github.com/forgelab-dev/lfa-forgenet/blob/v0.1.0/README.md) ; l'état détaillé dans la [matrice fonctionnelle](https://github.com/forgelab-dev/lfa-forgenet/blob/v0.1.0/docs/ForgeNet_Matrice_Fonctionnelle_Complete_Dev.md).

### Fonctionnalités

* **installation :** `deploy/install.sh` pour Debian et Ubuntu, serveur et Caddy en conteneurs durcis ; image `ghcr.io/forgelab-dev/forgenet-server` pour amd64 et arm64, signée par cosign, avec provenance et SBOM ([#15](https://github.com/forgelab-dev/lfa-forgenet/issues/15), [#16](https://github.com/forgelab-dev/lfa-forgenet/issues/16))
* **déploiements :** stacks Docker Compose déployées, mises à jour et supprimées depuis le dashboard, mises en file et reprises au redémarrage du serveur ; suivi en direct avec leur journal, état réel de chaque stack ([#7](https://github.com/forgelab-dev/lfa-forgenet/issues/7), [#48](https://github.com/forgelab-dev/lfa-forgenet/issues/48))
* **domaines et HTTPS :** un domaine par service, Caddyfile généré et rechargé par l'API d'administration de Caddy, certificats Let's Encrypt ([#10](https://github.com/forgelab-dev/lfa-forgenet/issues/10))
* **surveillance :** processeur, mémoire, disque et réseau de l'hôte et de chaque conteneur, en direct par WebSocket compressé, avec la dernière heure gardée en mémoire ; reconnexion propre sur une connexion lente ou coupée ([#11](https://github.com/forgelab-dev/lfa-forgenet/issues/11), [#49](https://github.com/forgelab-dev/lfa-forgenet/issues/49))
* **conteneurs :** lister, consulter, démarrer, arrêter, redémarrer, lire les journaux ([#6](https://github.com/forgelab-dev/lfa-forgenet/issues/6))
* **comptes :** connexion par identifiant et mot de passe, rôles administrateur et membre vérifiés à chaque appel, tentatives limitées, journal d'audit ([#8](https://github.com/forgelab-dev/lfa-forgenet/issues/8), [#9](https://github.com/forgelab-dev/lfa-forgenet/issues/9))
* **dashboard :** connexion, vue d'ensemble, conteneurs, déploiements, domaines et surveillance, servi par le serveur lui-même à la même origine que l'API ([#9](https://github.com/forgelab-dev/lfa-forgenet/issues/9), [#15](https://github.com/forgelab-dev/lfa-forgenet/issues/15))
* **api :** contrat gRPC v1 (sessions, conteneurs, déploiements, domaines, métriques), servi aussi en Connect et gRPC-Web, avec des clients générés en TypeScript et en Dart
* **serveur :** configuration, transports HTTP et gRPC, sondes de santé, stockage SQLite avec migrations versionnées ([#4](https://github.com/forgelab-dev/lfa-forgenet/issues/4), [#5](https://github.com/forgelab-dev/lfa-forgenet/issues/5))

### Corrections

* **sécurité :** golang.org/x/net 0.62.0 (GO-2026-6866, GO-2026-6860) ; minimatch 11.0.8 dans l'outillage du dashboard (GHSA-g3hv-75wg-m249)
* **auth :** `/readyz` ne détaille l'état des dépendances qu'aux appelants autorisés ; un appel abandonné par le client n'est plus compté comme une panne
* **serveur :** flux gRPC protégés contre les paniques ; horodatages SQLite fiabilisés
* **dashboard :** l'heure des dernières mesures ne s'affiche qu'après une coupure
