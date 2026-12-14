-- Migration 0012 : télémétrie opt-in (ADR-0017, #109).
-- Une seule ligne (id = 1), présente seulement quand l'administrateur a
-- activé la télémétrie. La désactiver supprime la ligne, et avec elle
-- l'identifiant : une réactivation en tire un nouveau, sans lien avec
-- l'ancien. last_sent_at évite un second envoi le même jour quand le serveur
-- redémarre.

CREATE TABLE telemetry (
    id           INTEGER PRIMARY KEY CHECK (id = 1),
    install_id   TEXT NOT NULL CHECK (length(install_id) = 32),
    enabled_by   TEXT NOT NULL DEFAULT '',
    enabled_at   TIMESTAMP NOT NULL,
    last_sent_at TIMESTAMP
);
