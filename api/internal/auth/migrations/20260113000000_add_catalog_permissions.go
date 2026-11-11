package migrations

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerCatalogPermissions(m *migrate.Migrations) {
	m.MustRegister(addCatalogPermissions, dropCatalogPermissions)
}

// addCatalogPermissions seeds the discipline/modality/capability/ruleset
// permissions on databases created before the catalog grew, and grants them
// to the admin role. It is idempotent: INSERT OR IGNORE leaves existing
// permissions and grants untouched.
func addCatalogPermissions(ctx context.Context, db *bun.DB) error {
	now := time.Now().UTC()
	for _, permission := range []struct {
		name        string
		description string
	}{
		{name: "disciplines.read", description: "Ver disciplinas"},
		{name: "disciplines.create", description: "Crear disciplinas"},
		{name: "disciplines.update", description: "Actualizar disciplinas"},
		{name: "disciplines.deactivate", description: "Desactivar disciplinas"},
		{name: "modalities.read", description: "Ver modalidades"},
		{name: "modalities.create", description: "Crear modalidades"},
		{name: "modalities.update", description: "Actualizar modalidades"},
		{name: "modalities.deactivate", description: "Desactivar modalidades"},
		{name: "capabilities.read", description: "Ver capacidades"},
		{name: "rulesets.read", description: "Ver reglamentos"},
		{name: "rulesets.create", description: "Crear reglamentos"},
		{name: "rulesets.update", description: "Actualizar reglamentos"},
		{name: "rulesets.publish", description: "Publicar reglamentos"},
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

func dropCatalogPermissions(ctx context.Context, db *bun.DB) error {
	for _, table := range []string{"role_permissions", "user_permissions"} {
		if _, err := db.ExecContext(ctx, `
DELETE FROM `+table+`
WHERE permission_id IN (
	SELECT id FROM permissions WHERE name IN (
		'disciplines.read', 'disciplines.create', 'disciplines.update', 'disciplines.deactivate',
		'modalities.read', 'modalities.create', 'modalities.update', 'modalities.deactivate',
		'capabilities.read',
		'rulesets.read', 'rulesets.create', 'rulesets.update', 'rulesets.publish'
	)
)`); err != nil {
			return fmt.Errorf("ungrant catalog permissions from %s: %w", table, err)
		}
	}
	if _, err := db.ExecContext(ctx, `
DELETE FROM permissions WHERE name IN (
	'disciplines.read', 'disciplines.create', 'disciplines.update', 'disciplines.deactivate',
	'modalities.read', 'modalities.create', 'modalities.update', 'modalities.deactivate',
	'capabilities.read',
	'rulesets.read', 'rulesets.create', 'rulesets.update', 'rulesets.publish'
)`); err != nil {
		return fmt.Errorf("delete catalog permissions: %w", err)
	}
	return nil
}
