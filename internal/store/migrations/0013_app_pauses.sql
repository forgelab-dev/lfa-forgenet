-- Migration 0013 : applications figées pendant une sauvegarde (ADR-0020, #192).
--
-- app_pauses : une ligne par application figée, écrite AVANT de la figer et
-- effacée après la reprise. Si ForgeNet s'arrête pendant la pause, il libère
-- au démarrage chaque conteneur noté ici : une application ne reste jamais
-- figée. Les conteneurs sont rangés dans l'ordre où ils ont été figés (JSON).
--
-- backup_settings : réglages de sauvegarde propres à une application. Sans
-- ligne, la pause dure 60 secondes au plus.

CREATE TABLE IF NOT EXISTS app_pauses (
    project_id TEXT PRIMARY KEY,
    containers TEXT NOT NULL,
    paused_at TIMESTAMP NOT NULL,
    deadline TIMESTAMP NOT NULL
);

CREATE TABLE IF NOT EXISTS backup_settings (
    project_id TEXT PRIMARY KEY,
    pause_limit_seconds INTEGER NOT NULL CHECK (pause_limit_seconds BETWEEN 5 AND 600),
    updated_by TEXT NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
