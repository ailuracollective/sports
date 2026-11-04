package migrations

import (
	"context"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// registerRevokedTokens is called from this file so Bun names the migration
// after this file's timestamp prefix.
func registerRevokedTokens(m *migrate.Migrations) {
	m.MustRegister(createRevokedTokens, dropRevokedTokens)
}

func createRevokedTokens(ctx context.Context, db *bun.DB) error {
	if _, err := db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS revoked_tokens (
    token_id   TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    revoked_at TIMESTAMP NOT NULL
)`); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx,
		`CREATE INDEX IF NOT EXISTS revoked_tokens_expires_at_idx ON revoked_tokens (expires_at)`)
	return err
}

func dropRevokedTokens(ctx context.Context, db *bun.DB) error {
	_, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS revoked_tokens`)
	return err
}
