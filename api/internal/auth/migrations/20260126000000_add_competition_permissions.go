package migrations

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerCompetitionPermissions(m *migrate.Migrations) {
	m.MustRegister(addCompetitionPermissions, dropCompetitionPermissions)
}

func addCompetitionPermissions(ctx context.Context, db *bun.DB) error {
	now := time.Now().UTC()
	for _, permission := range []struct {
		name        string
		description string
	}{
		{name: "seasons.read", description: "Ver temporadas"},
		{name: "seasons.create", description: "Crear temporadas"},
		{name: "seasons.update", description: "Actualizar temporadas"},
		{name: "championships.read", description: "Ver campeonatos"},
		{name: "championships.create", description: "Crear campeonatos"},
		{name: "championships.update", description: "Actualizar campeonatos"},
		{name: "competitions.read", description: "Ver competiciones"},
		{name: "competitions.create", description: "Crear competiciones"},
		{name: "competitions.update", description: "Actualizar competiciones"},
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

func dropCompetitionPermissions(ctx context.Context, db *bun.DB) error {
	names := []string{
		"seasons.read", "seasons.create", "seasons.update",
		"championships.read", "championships.create", "championships.update",
		"competitions.read", "competitions.create", "competitions.update",
	}
	for _, table := range []string{"role_permissions", "user_permissions"} {
		if _, err := db.ExecContext(ctx, `
DELETE FROM `+table+`
WHERE permission_id IN (
	SELECT id FROM permissions WHERE name IN ('seasons.read','seasons.create','seasons.update','championships.read','championships.create','championships.update','competitions.read','competitions.create','competitions.update')
)`); err != nil {
			return fmt.Errorf("ungrant competition permissions from %s: %w", table, err)
		}
	}
	if _, err := db.ExecContext(ctx, `
DELETE FROM permissions WHERE name IN ('seasons.read','seasons.create','seasons.update','championships.read','championships.create','championships.update','competitions.read','competitions.create','competitions.update')
`); err != nil {
		return fmt.Errorf("delete competition permissions: %w", err)
	}
	_ = names
	return nil
}
