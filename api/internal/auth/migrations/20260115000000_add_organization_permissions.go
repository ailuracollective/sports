package migrations

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerOrganizationPermissions(m *migrate.Migrations) {
	m.MustRegister(addOrganizationPermissions, dropOrganizationPermissions)
}

// addOrganizationPermissions seeds the neighborhood, institution and team
// permissions on databases created before the organization slice existed, and
// grants them to the admin role. It is idempotent: INSERT OR IGNORE leaves
// existing permissions and grants untouched.
func addOrganizationPermissions(ctx context.Context, db *bun.DB) error {
	now := time.Now().UTC()
	for _, permission := range []struct {
		name        string
		description string
	}{
		{name: "neighborhoods.read", description: "Ver barrios"},
		{name: "neighborhoods.create", description: "Crear barrios"},
		{name: "neighborhoods.update", description: "Actualizar barrios"},
		{name: "neighborhoods.deactivate", description: "Desactivar barrios"},
		{name: "institutions.read", description: "Ver instituciones"},
		{name: "institutions.create", description: "Crear instituciones"},
		{name: "institutions.update", description: "Actualizar instituciones"},
		{name: "institutions.deactivate", description: "Desactivar instituciones"},
		{name: "teams.read", description: "Ver equipos"},
		{name: "teams.create", description: "Crear equipos"},
		{name: "teams.update", description: "Actualizar equipos"},
		{name: "teams.deactivate", description: "Desactivar equipos"},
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

func dropOrganizationPermissions(ctx context.Context, db *bun.DB) error {
	for _, table := range []string{"role_permissions", "user_permissions"} {
		if _, err := db.ExecContext(ctx, `
DELETE FROM `+table+`
WHERE permission_id IN (
	SELECT id FROM permissions WHERE name IN (
		'neighborhoods.read', 'neighborhoods.create', 'neighborhoods.update', 'neighborhoods.deactivate',
		'institutions.read', 'institutions.create', 'institutions.update', 'institutions.deactivate',
		'teams.read', 'teams.create', 'teams.update', 'teams.deactivate'
	)
)`); err != nil {
			return fmt.Errorf("ungrant organization permissions from %s: %w", table, err)
		}
	}
	if _, err := db.ExecContext(ctx, `
DELETE FROM permissions WHERE name IN (
	'neighborhoods.read', 'neighborhoods.create', 'neighborhoods.update', 'neighborhoods.deactivate',
	'institutions.read', 'institutions.create', 'institutions.update', 'institutions.deactivate',
	'teams.read', 'teams.create', 'teams.update', 'teams.deactivate'
)`); err != nil {
		return fmt.Errorf("delete organization permissions: %w", err)
	}
	return nil
}
