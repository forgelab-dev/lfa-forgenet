-- Migration 0011 : applications reliées à une base du Marketplace
-- (ADR-0018, #123).
-- Une ligne par service d'application branché sur le réseau des services
-- d'une base (forgenet-svc-<database_project_id>). On relie un service, pas
-- toute la stack : seul ce service joint la base. La ligne est la source de
-- vérité : le service est rebranché après chaque déploiement de son
-- application et au démarrage du serveur.

CREATE TABLE IF NOT EXISTS service_links (
    id TEXT PRIMARY KEY,
    database_project_id TEXT NOT NULL,
    app_project_id TEXT NOT NULL,
    app_service TEXT NOT NULL,
    created_by TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    UNIQUE (database_project_id, app_project_id, app_service),
    CHECK (database_project_id <> app_project_id)
);

CREATE INDEX IF NOT EXISTS idx_service_links_app ON service_links(app_project_id, app_service);
