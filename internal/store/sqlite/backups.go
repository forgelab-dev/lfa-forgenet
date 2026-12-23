package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

type backupsStore struct {
	db *sql.DB
}

func newBackupsStore(db *sql.DB) store.BackupStore {
	return &backupsStore{db: db}
}

func (s *backupsStore) CreateAppPause(ctx context.Context, p *store.AppPause) error {
	containers, err := json.Marshal(p.Containers)
	if err != nil {
		return fmt.Errorf("encodage des conteneurs figés : %w", err)
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO app_pauses (project_id, containers, paused_at, deadline) VALUES (?, ?, ?, ?)`,
		p.ProjectID, string(containers), formatTime(p.PausedAt), formatTime(p.Deadline),
	)
	if err != nil {
		return wrapWriteError(err, "note de la pause")
	}
	return nil
}

func (s *backupsStore) DeleteAppPause(ctx context.Context, projectID string) error {
	return execOne(ctx, s.db, "effacement de la pause", `DELETE FROM app_pauses WHERE project_id = ?`, projectID)
}

func (s *backupsStore) ListAppPauses(ctx context.Context) ([]*store.AppPause, error) {
	return queryAll(ctx, s.db, "liste des pauses", scanAppPause,
		`SELECT project_id, containers, paused_at, deadline FROM app_pauses ORDER BY paused_at, project_id`)
}

func scanAppPause(row scanner) (*store.AppPause, error) {
	var (
		p          store.AppPause
		containers string
	)
	if err := row.Scan(&p.ProjectID, &containers, &p.PausedAt, &p.Deadline); err != nil {
		return nil, wrapReadError(err, "lecture de la pause")
	}
	if err := json.Unmarshal([]byte(containers), &p.Containers); err != nil {
		return nil, fmt.Errorf("lecture des conteneurs figés de %s : %w", p.ProjectID, err)
	}
	return &p, nil
}

func (s *backupsStore) GetBackupSettings(ctx context.Context, projectID string) (*store.BackupSettings, error) {
	var (
		b       store.BackupSettings
		seconds int64
	)
	err := s.db.QueryRowContext(ctx,
		`SELECT project_id, pause_limit_seconds, updated_by, updated_at FROM backup_settings WHERE project_id = ?`,
		projectID).Scan(&b.ProjectID, &seconds, &b.UpdatedBy, &b.UpdatedAt)
	if err != nil {
		return nil, wrapReadError(err, "lecture des réglages de sauvegarde")
	}
	b.PauseLimit = time.Duration(seconds) * time.Second
	return &b, nil
}

// SaveBackupSettings remplace les réglages de l'application. La table refuse
// une pause hors de 5 secondes à 10 minutes.
func (s *backupsStore) SaveBackupSettings(ctx context.Context, b *store.BackupSettings) error {
	if b.PauseLimit%time.Second != 0 {
		return fmt.Errorf("enregistrement des réglages de sauvegarde : durée de pause %s non entière", b.PauseLimit)
	}
	if b.UpdatedAt.IsZero() {
		b.UpdatedAt = time.Now().UTC()
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO backup_settings (project_id, pause_limit_seconds, updated_by, updated_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT (project_id) DO UPDATE SET
		   pause_limit_seconds = excluded.pause_limit_seconds, updated_by = excluded.updated_by, updated_at = excluded.updated_at`,
		b.ProjectID, int64(b.PauseLimit/time.Second), b.UpdatedBy, formatTime(b.UpdatedAt),
	)
	if err != nil {
		return wrapWriteError(err, "enregistrement des réglages de sauvegarde")
	}
	return nil
}
