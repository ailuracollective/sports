package migrations

import (
	"context"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerPasswordResets(m *migrate.Migrations) {
	m.MustRegister(createPasswordResets, dropPasswordResets)
}

func createPasswordResets(ctx context.Context, db *bun.DB) error {
	if _, err := db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS password_reset_tokens (
    token_hash TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL,
    used_at    TIMESTAMP
)`); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx,
		`CREATE INDEX IF NOT EXISTS password_reset_tokens_user_id_idx ON password_reset_tokens (user_id)`); err != nil {
		return err
	}
	// Existing accounts start at version 0: their access tokens stay valid
	// until they change or reset the password for the first time.
	_, err := db.ExecContext(ctx, `ALTER TABLE users ADD COLUMN token_version INTEGER NOT NULL DEFAULT 0`)
	return err
}

func dropPasswordResets(ctx context.Context, db *bun.DB) error {
	if _, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS password_reset_tokens`); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `ALTER TABLE users DROP COLUMN token_version`)
	return err
}
