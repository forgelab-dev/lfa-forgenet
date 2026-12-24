package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/forgelab-dev/lfa-forgenet/internal/store"
)

type secretsStore struct {
	db *sql.DB
}

type sealedRow struct {
	id     string
	sealed []byte
}

// ResealSecrets rechiffre tout dans une seule transaction. Les noms de table
// et de colonne viennent de store.SealedColumns, jamais d'une entrée.
func (s *secretsStore) ResealSecrets(ctx context.Context, reseal func(purpose string, sealed []byte) ([]byte, error)) (int, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("rechiffrement des secrets : %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	count := 0
	for _, c := range store.SealedColumns {
		rows, err := readSealed(ctx, tx, c)
		if err != nil {
			return 0, err
		}
		for _, r := range rows {
			next, err := reseal(c.Purpose, r.sealed)
			if err != nil {
				return 0, fmt.Errorf("%s.%s (%s) : %w", c.Table, c.Column, r.id, err)
			}
			//nolint:gosec // table et colonne viennent de store.SealedColumns
			if _, err := tx.ExecContext(ctx, `UPDATE `+c.Table+` SET `+c.Column+` = ? WHERE id = ?`, next, r.id); err != nil {
				return 0, fmt.Errorf("écriture de %s.%s : %w", c.Table, c.Column, err)
			}
			count++
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("rechiffrement des secrets : %w", err)
	}
	return count, nil
}

func readSealed(ctx context.Context, tx *sql.Tx, c store.SealedColumn) ([]sealedRow, error) {
	//nolint:gosec // table et colonne viennent de store.SealedColumns
	rows, err := tx.QueryContext(ctx, `SELECT CAST(id AS TEXT), `+c.Column+` FROM `+c.Table+` WHERE `+c.Column+` IS NOT NULL ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("lecture de %s.%s : %w", c.Table, c.Column, err)
	}
	defer func() { _ = rows.Close() }()
	var out []sealedRow
	for rows.Next() {
		var r sealedRow
		if err := rows.Scan(&r.id, &r.sealed); err != nil {
			return nil, fmt.Errorf("lecture de %s.%s : %w", c.Table, c.Column, err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
