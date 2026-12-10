-- Migration 0010 : services joignables d'une installation du Marketplace
-- (ADR-0018, #123).
-- tcp_services garde, en JSON, les services du template qui déclarent un port
-- tcp et ce port : [{"service":"postgres","port":5432}]. ForgeNet les branche
-- sur le réseau interne de la base. Vide pour un fichier Compose déployé à la
-- main, qui n'expose rien aux autres applications.

ALTER TABLE deployments ADD COLUMN tcp_services TEXT NOT NULL DEFAULT '';
