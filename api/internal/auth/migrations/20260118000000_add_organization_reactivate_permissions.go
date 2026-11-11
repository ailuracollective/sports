package migrations

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerOrganizationReactivatePermissions(m *migrate.Migrations) {
	m.MustRegister(addOrganizationReactivatePermissions, dropOrganizationReactivatePermissions)
}

// addOrganizationReactivatePermissions seeds the institution reactivation
// permission on databases created before the lifecycle gained a return path,
// and grants it to the admin role. It is idempotent.
func addOrganizationReactivatePermissions(ctx context.Context, db *bun.DB) error {
	now := time.Now().UTC()
	for _, permission := range []struct {
		name        string
		description string
	}{
		{name: "institutions.reactivate", description: "Reactivar instituciones"},
	} {
		permissionID := uuid.NewString()
		if _, err := db.ExecContext(ctx,
			`INSERT OR IGNORE INTO permissions (id, name, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
			permissionID, permission.name, permission.description, now, now); err != nil {
			return fmt.Errorf("seed permission %s: %w", permission.name, err)
		}
		if _, err := db.ExecContext(ctx, `
INSERT OR IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r, permissions p
WHERE r.name = 'admin' AND p.name = ?`, permission.name); err != nil {
			return fmt.Errorf("grant %s to admin: %w", permission.name, err)
		}
	}
	return nil
}

func dropOrganizationReactivatePermissions(ctx context.Context, db *bun.DB) error {
	for _, table := range []string{"role_permissions", "user_permissions"} {
		if _, err := db.ExecContext(ctx, `
DELETE FROM `+table+`
WHERE permission_id IN (
	SELECT id FROM permissions WHERE name = 'institutions.reactivate'
)`); err != nil {
			return fmt.Errorf("ungrant organization reactivate permissions from %s: %w", table, err)
		}
	}
	if _, err := db.ExecContext(ctx, `
DELETE FROM permissions WHERE name = 'institutions.reactivate'`); err != nil {
		return fmt.Errorf("delete organization reactivate permissions: %w", err)
	}
	return nil
}
