// Package migrations defines the durable mail outbox schema.
package migrations

import (
	"context"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// Migrations returns the outbox migrations. Bun derives each migration name
// from the file that registers it.
func Migrations() *migrate.Migrations {
	m := migrate.NewMigrations()
	registerMailOutbox(m)
	return m
}

func registerMailOutbox(m *migrate.Migrations) {
	m.MustRegister(createMailOutbox, dropMailOutbox)
}

func createMailOutbox(ctx context.Context, db *bun.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS mail_outbox (
    id              TEXT PRIMARY KEY,
    dedupe_key      TEXT UNIQUE,
    state           TEXT NOT NULL,
    message         BLOB NOT NULL,
    attempts        INTEGER NOT NULL DEFAULT 0,
    max_attempts    INTEGER NOT NULL DEFAULT 5,
    last_error      TEXT NOT NULL DEFAULT '',
    next_attempt_at TIMESTAMP NOT NULL,
    created_at      TIMESTAMP NOT NULL,
    updated_at      TIMESTAMP NOT NULL
)`,
		`CREATE INDEX IF NOT EXISTS mail_outbox_claim_idx ON mail_outbox (state, next_attempt_at)`,
		`CREATE INDEX IF NOT EXISTS mail_outbox_retention_idx ON mail_outbox (state, updated_at)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}

func dropMailOutbox(ctx context.Context, db *bun.DB) error {
	_, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS mail_outbox`)
	return err
}
