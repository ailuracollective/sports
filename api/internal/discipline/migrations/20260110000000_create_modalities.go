package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// registerModalities is called from this file so Bun names the migration after
// this file's timestamp prefix.
func registerModalities(m *migrate.Migrations) {
	m.MustRegister(createModalities, dropModalities)
}

// createModalities adds the modality table. A modality belongs to one
// discipline and its code is unique within that discipline; the index is named
// and standalone for the same reason as the discipline code index. Age and
// gender are categories, not modalities, so no column classifies a participant.
func createModalities(ctx context.Context, db *bun.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS modalities (
    id            TEXT PRIMARY KEY,
    discipline_id TEXT NOT NULL REFERENCES disciplines(id),
    code          TEXT NOT NULL,
    name          TEXT NOT NULL,
    description   TEXT NOT NULL DEFAULT '',
    source        TEXT NOT NULL CHECK (source IN ('builtin', 'custom')),
    active        INTEGER NOT NULL DEFAULT 1,
    created_at    TIMESTAMP NOT NULL,
    updated_at    TIMESTAMP NOT NULL
)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS modalities_discipline_code_key ON modalities (discipline_id, code)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("create modalities: %w", err)
		}
	}
	return nil
}

func dropModalities(ctx context.Context, db *bun.DB) error {
	_, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS modalities`)
	return err
}
