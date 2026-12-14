package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

type telemetryStore struct {
	db *sql.DB
}

func newTelemetryStore(db *sql.DB) store.TelemetryStore {
	return &telemetryStore{db: db}
}

func (s *telemetryStore) GetTelemetry(ctx context.Context) (*store.Telemetry, error) {
	var (
		t        store.Telemetry
		lastSent sql.NullTime
	)
	err := s.db.QueryRowContext(ctx,
		`SELECT install_id, enabled_by, enabled_at, last_sent_at FROM telemetry WHERE id = 1`,
	).Scan(&t.InstallID, &t.EnabledBy, &t.EnabledAt, &lastSent)
	if err != nil {
		return nil, wrapReadError(err, "lecture du réglage de télémétrie")
	}
	if lastSent.Valid {
		at := lastSent.Time
		t.LastSentAt = &at
	}
	return &t, nil
}

func (s *telemetryStore) EnableTelemetry(ctx context.Context, t *store.Telemetry) (bool, error) {
	if t.EnabledAt.IsZero() {
		t.EnabledAt = time.Now().UTC()
	}
	// ON CONFLICT DO NOTHING : deux activations simultanées gardent la
	// première, au lieu de remplacer un identifiant déjà envoyé.
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO telemetry (id, install_id, enabled_by, enabled_at) VALUES (1, ?, ?, ?)
		 ON CONFLICT (id) DO NOTHING`,
		t.InstallID, t.EnabledBy, formatTime(t.EnabledAt),
	)
	if err != nil {
		return false, fmt.Errorf("activation de la télémétrie : %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("activation de la télémétrie : %w", err)
	}
	return n > 0, nil
}

func (s *telemetryStore) DisableTelemetry(ctx context.Context) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `DELETE FROM telemetry WHERE id = 1 RETURNING install_id`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("désactivation de la télémétrie : %w", err)
	}
	return id, nil
}

func (s *telemetryStore) MarkTelemetrySent(ctx context.Context, installID string, at time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE telemetry SET last_sent_at = ? WHERE id = 1 AND install_id = ?`,
		formatTime(at), installID,
	)
	if err != nil {
		return fmt.Errorf("note de l'envoi de télémétrie : %w", err)
	}
	return nil
}
