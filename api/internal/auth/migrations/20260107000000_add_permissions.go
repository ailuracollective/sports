package migrations

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

func registerPermissions(m *migrate.Migrations) {
	m.MustRegister(addPermissions, dropPermissions)
}

// addPermissions creates the Laravel-style authorization tables, seeds the
// built-in roles and the permission catalog, copies each account's single role
// into user_roles and drops the old users.role column.
func addPermissions(ctx context.Context, db *bun.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS permissions (
			id          TEXT PRIMARY KEY,
			name        TEXT NOT NULL UNIQUE,
			description TEXT NOT NULL DEFAULT '',
			created_at  TIMESTAMP NOT NULL,
			updated_at  TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS roles (
			id          TEXT PRIMARY KEY,
			name        TEXT NOT NULL UNIQUE,
			description TEXT NOT NULL DEFAULT '',
			created_at  TIMESTAMP NOT NULL,
			updated_at  TIMESTAMP NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS role_permissions (
			role_id       TEXT NOT NULL,
			permission_id TEXT NOT NULL,
			PRIMARY KEY (role_id, permission_id)
		)`,
		`CREATE TABLE IF NOT EXISTS user_roles (
			user_id TEXT NOT NULL,
			role_id TEXT NOT NULL,
			PRIMARY KEY (user_id, role_id)
		)`,
		`CREATE TABLE IF NOT EXISTS user_permissions (
			user_id       TEXT NOT NULL,
			permission_id TEXT NOT NULL,
			PRIMARY KEY (user_id, permission_id)
		)`,
		`CREATE INDEX IF NOT EXISTS role_permissions_permission_id_idx ON role_permissions (permission_id)`,
		`CREATE INDEX IF NOT EXISTS user_roles_role_id_idx ON user_roles (role_id)`,
		`CREATE INDEX IF NOT EXISTS user_permissions_permission_id_idx ON user_permissions (permission_id)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("create authorization schema: %w", err)
		}
	}

	now := time.Now().UTC()
	roleIDs := make(map[string]string, 2)
	for _, role := range []struct {
		name        string
		description string
	}{
		{name: domain.RoleUserName, description: "Cuenta estándar"},
		{name: domain.RoleAdminName, description: "Acceso completo"},
	} {
		roleID := uuid.NewString()
		roleIDs[role.name] = roleID
		if _, err := db.ExecContext(ctx,
			`INSERT INTO roles (id, name, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
			roleID, role.name, role.description, now, now); err != nil {
			return fmt.Errorf("seed role %s: %w", role.name, err)
		}
	}

	adminID := roleIDs[domain.RoleAdminName]
	for _, permission := range domain.Catalog() {
		permissionID := uuid.NewString()
		if _, err := db.ExecContext(ctx,
			`INSERT INTO permissions (id, name, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
			permissionID, permission.Name, permission.Description, now, now); err != nil {
			return fmt.Errorf("seed permission %s: %w", permission.Name, err)
		}
		if _, err := db.ExecContext(ctx,
			`INSERT INTO role_permissions (role_id, permission_id) VALUES (?, ?)`,
			adminID, permissionID); err != nil {
			return fmt.Errorf("grant %s to admin: %w", permission.Name, err)
		}
	}

	// Move the single legacy role into the pivot. Unknown values fall back to
	// the regular role so every existing account keeps working.
	hasRole, err := usersColumnExists(ctx, db, "role")
	if err != nil {
		return err
	}
	if !hasRole {
		return nil
	}
	if _, err := db.ExecContext(ctx, `
INSERT OR IGNORE INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u
JOIN roles r ON r.name = CASE WHEN u.role IN ('admin', 'user') THEN u.role ELSE 'user' END`); err != nil {
		return fmt.Errorf("copy legacy roles: %w", err)
	}
	if _, err := db.ExecContext(ctx, `ALTER TABLE users DROP COLUMN role`); err != nil {
		return fmt.Errorf("drop users.role: %w", err)
	}
	return nil
}

func dropPermissions(ctx context.Context, db *bun.DB) error {
	if _, err := db.ExecContext(ctx,
		`ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'user'`); err != nil {
		return err
	}
	// With multi-role accounts the old column can only keep one: admin wins.
	if _, err := db.ExecContext(ctx, `
UPDATE users SET role = COALESCE((
	SELECT r.name
	FROM user_roles ur
	JOIN roles r ON r.id = ur.role_id
	WHERE ur.user_id = users.id AND r.name IN ('admin', 'user')
	ORDER BY CASE r.name WHEN 'admin' THEN 0 ELSE 1 END
	LIMIT 1
), 'user')`); err != nil {
		return err
	}
	for _, table := range []string{"user_permissions", "user_roles", "role_permissions", "roles", "permissions"} {
		if _, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS `+table); err != nil {
			return err
		}
	}
	return nil
}
