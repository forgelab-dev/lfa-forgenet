package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

const (
	serviceLinkColumns = `id, database_project_id, app_project_id, app_service, created_by, created_at`
	selectServiceLink  = `SELECT ` + serviceLinkColumns + ` FROM service_links`
	serviceLinkOrder   = ` ORDER BY database_project_id, app_project_id, app_service`
)

type serviceLinksStore struct {
	db *sql.DB
}

func newServiceLinksStore(db *sql.DB) store.ServiceLinkStore {
	return &serviceLinksStore{db: db}
}

func (s *serviceLinksStore) CreateServiceLink(ctx context.Context, l *store.ServiceLink) error {
	if l.CreatedAt.IsZero() {
		l.CreatedAt = time.Now().UTC()
	}
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO service_links (`+serviceLinkColumns+`) VALUES (?, ?, ?, ?, ?, ?)`,
		l.ID, l.DatabaseProjectID, l.AppProjectID, l.AppService, l.CreatedBy, formatTime(l.CreatedAt),
	)
	if err != nil {
		return wrapWriteError(err, "insertion de la liaison")
	}
	return nil
}

func (s *serviceLinksStore) GetServiceLink(ctx context.Context, id string) (*store.ServiceLink, error) {
	return scanServiceLink(s.db.QueryRowContext(ctx, selectServiceLink+` WHERE id = ?`, id))
}

func (s *serviceLinksStore) ListServiceLinks(ctx context.Context, projectID string) ([]*store.ServiceLink, error) {
	if projectID == "" {
		return queryAll(ctx, s.db, "liste des liaisons", scanServiceLink, selectServiceLink+serviceLinkOrder)
	}
	return queryAll(ctx, s.db, "liste des liaisons", scanServiceLink,
		selectServiceLink+` WHERE database_project_id = ? OR app_project_id = ?`+serviceLinkOrder, projectID, projectID)
}

func (s *serviceLinksStore) DeleteServiceLink(ctx context.Context, id string) error {
	return execOne(ctx, s.db, "suppression de la liaison", `DELETE FROM service_links WHERE id = ?`, id)
}

func scanServiceLink(row scanner) (*store.ServiceLink, error) {
	var l store.ServiceLink
	if err := row.Scan(&l.ID, &l.DatabaseProjectID, &l.AppProjectID, &l.AppService, &l.CreatedBy, &l.CreatedAt); err != nil {
		return nil, wrapReadError(err, "lecture de la liaison")
	}
	return &l, nil
}
