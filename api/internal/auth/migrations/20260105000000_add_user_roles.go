package migrations

import (
	"context"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerUserRoles(m *migrate.Migrations) {
	m.MustRegister(addUserRoles, dropUserRoles)
}

func addUserRoles(ctx context.Context, db *bun.DB) error {
	// Existing accounts become regular users; an administrator promotes them
	// later through ADMIN_EMAILS or a direct database update.
	_, err := db.ExecContext(ctx, `ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'user'`)
	return err
}

func dropUserRoles(ctx context.Context, db *bun.DB) error {
	_, err := db.ExecContext(ctx, `ALTER TABLE users DROP COLUMN role`)
	return err
}
