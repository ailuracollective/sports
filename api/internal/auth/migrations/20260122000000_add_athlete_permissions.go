package migrations

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerAthletePermissions(m *migrate.Migrations) {
	m.MustRegister(addAthletePermissions, dropAthletePermissions)
}

// addAthletePermissions seeds the athlete permissions on databases created
// before the athlete slice existed, and grants them to the admin role. It is
// idempotent: INSERT OR IGNORE leaves existing permissions and grants
// untouched.
func addAthletePermissions(ctx context.Context, db *bun.DB) error {
	now := time.Now().UTC()
	for _, permission := range []struct {
		name        string
		description string
	}{
		{name: "athletes.read", description: "Ver deportistas"},
		{name: "athletes.create", description: "Registrar deportistas"},
		{name: "athletes.update", description: "Actualizar deportistas"},
		{name: "athletes.affiliations.manage", description: "Cambiar la institución de un deportista"},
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

func dropAthletePermissions(ctx context.Context, db *bun.DB) error {
	for _, table := range []string{"role_permissions", "user_permissions"} {
		if _, err := db.ExecContext(ctx, `
DELETE FROM `+table+`
WHERE permission_id IN (
	SELECT id FROM permissions WHERE name IN (
		'athletes.read', 'athletes.create', 'athletes.update', 'athletes.affiliations.manage'
	)
)`); err != nil {
			return fmt.Errorf("ungrant athlete permissions from %s: %w", table, err)
		}
	}
	if _, err := db.ExecContext(ctx, `
DELETE FROM permissions WHERE name IN (
	'athletes.read', 'athletes.create', 'athletes.update', 'athletes.affiliations.manage'
)`); err != nil {
		return fmt.Errorf("delete athlete permissions: %w", err)
	}
	return nil
}
