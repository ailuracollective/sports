package migrations

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
)

func TestAddPermissionsMigratesLegacyRoles(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.ExecContext(ctx, `CREATE TABLE users (id TEXT PRIMARY KEY, role TEXT NOT NULL DEFAULT 'user')`); err != nil {
		t.Fatalf("create users: %v", err)
	}
	for id, role := range map[string]string{
		"admin-1": "admin",
		"user-1":  "user",
		"legacy":  "member",
	} {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO users (id, role) VALUES (?, ?)`, id, role); err != nil {
			t.Fatalf("insert user %s: %v", id, err)
		}
	}

	if err := addPermissions(ctx, db); err != nil {
		t.Fatalf("addPermissions() error = %v", err)
	}

	if hasRole, err := usersColumnExists(ctx, db, "role"); err != nil {
		t.Fatalf("usersColumnExists() error = %v", err)
	} else if hasRole {
		t.Error("users.role still exists after the migration")
	}

	var roles, permissions int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM roles`).Scan(&roles); err != nil {
		t.Fatal(err)
	}
	if roles != 2 {
		t.Errorf("roles = %d, want 2", roles)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM permissions`).Scan(&permissions); err != nil {
		t.Fatal(err)
	}
	if want := len(domain.Catalog()); permissions != want {
		t.Errorf("permissions = %d, want %d", permissions, want)
	}

	var adminPermissions, userPermissions int
	if err := db.QueryRowContext(ctx, `
SELECT count(*) FROM role_permissions rp
JOIN roles r ON r.id = rp.role_id
WHERE r.name = ?`, domain.RoleAdminName).Scan(&adminPermissions); err != nil {
		t.Fatal(err)
	}
	if want := len(domain.Catalog()); adminPermissions != want {
		t.Errorf("admin permissions = %d, want %d", adminPermissions, want)
	}
	if err := db.QueryRowContext(ctx, `
SELECT count(*) FROM role_permissions rp
JOIN roles r ON r.id = rp.role_id
WHERE r.name = ?`, domain.RoleUserName).Scan(&userPermissions); err != nil {
		t.Fatal(err)
	}
	if userPermissions != 0 {
		t.Errorf("user permissions = %d, want 0", userPermissions)
	}

	for userID, wantRole := range map[string]string{
		"admin-1": domain.RoleAdminName,
		"user-1":  domain.RoleUserName,
		"legacy":  domain.RoleUserName,
	} {
		var role string
		if err := db.QueryRowContext(ctx, `
SELECT r.name FROM user_roles ur
JOIN roles r ON r.id = ur.role_id
WHERE ur.user_id = ?`, userID).Scan(&role); err != nil {
			t.Fatalf("role of %s: %v", userID, err)
		}
		if role != wantRole {
			t.Errorf("role of %s = %q, want %q", userID, role, wantRole)
		}
	}
}
