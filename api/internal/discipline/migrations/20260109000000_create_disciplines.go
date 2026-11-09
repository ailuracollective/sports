// Package migrations defines the sports discipline catalog schema.
package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// Migrations returns the discipline migrations. Bun derives each migration
// name from the file that registers it.
func Migrations() *migrate.Migrations {
	m := migrate.NewMigrations()
	registerDisciplines(m)
	registerModalities(m)
	return m
}

func registerDisciplines(m *migrate.Migrations) {
	m.MustRegister(createDisciplines, dropDisciplines)
}

// createDisciplines adds the catalog table. The code index is a named,
// standalone statement so a later scope (an organization) drops and recreates
// one index instead of rebuilding the table.
func createDisciplines(ctx context.Context, db *bun.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS disciplines (
    id          TEXT PRIMARY KEY,
    code        TEXT NOT NULL,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    source      TEXT NOT NULL CHECK (source IN ('builtin', 'custom')),
    active      INTEGER NOT NULL DEFAULT 1,
    created_at  TIMESTAMP NOT NULL,
    updated_at  TIMESTAMP NOT NULL
)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS disciplines_code_key ON disciplines (code)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("create disciplines: %w", err)
		}
	}
	return nil
}

func dropDisciplines(ctx context.Context, db *bun.DB) error {
	_, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS disciplines`)
	return err
}
