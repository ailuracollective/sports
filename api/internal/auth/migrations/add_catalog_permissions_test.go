package migrations

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/database"
)

func TestAddCatalogPermissionsIsIdempotent(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.ExecContext(ctx, `CREATE TABLE users (id TEXT PRIMARY KEY, role TEXT NOT NULL DEFAULT 'user')`); err != nil {
		t.Fatalf("create users: %v", err)
	}
	if err := addPermissions(ctx, db); err != nil {
		t.Fatalf("addPermissions() error = %v", err)
	}

	// Simulate a previously-migrated database, where addPermissions did not
	// seed the catalog permissions at all: drop every catalog row, so the
	// count below proves the migration's literal list is complete.
	catalogNames := []string{
		"disciplines.read", "disciplines.create", "disciplines.update", "disciplines.deactivate",
		"modalities.read", "modalities.create", "modalities.update", "modalities.deactivate",
		"capabilities.read",
		"rulesets.read", "rulesets.create", "rulesets.update", "rulesets.publish",
	}
	for _, name := range catalogNames {
		if _, err := db.ExecContext(ctx, `DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE name = ?)`, name); err != nil {
			t.Fatalf("delete role_permissions %s: %v", name, err)
		}
		if _, err := db.ExecContext(ctx, `DELETE FROM permissions WHERE name = ?`, name); err != nil {
			t.Fatalf("delete permission %s: %v", name, err)
		}
	}

	if err := addCatalogPermissions(ctx, db); err != nil {
		t.Fatalf("addCatalogPermissions() error = %v", err)
	}
	// A second run must not duplicate or fail.
	if err := addCatalogPermissions(ctx, db); err != nil {
		t.Fatalf("second addCatalogPermissions() error = %v", err)
	}

	var permissions int
	selectCount := func(query string) int {
		var n int
		if err := db.QueryRowContext(ctx, query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	permissions = selectCount(`SELECT count(*) FROM permissions`)

	if want := len(domain.Catalog()); permissions != want {
		t.Errorf("permissions = %d, want %d", permissions, want)
	}
	if got := selectCount(`SELECT count(*) FROM permissions WHERE name IN (
		'disciplines.read', 'disciplines.create', 'disciplines.update', 'disciplines.deactivate',
		'modalities.read', 'modalities.create', 'modalities.update', 'modalities.deactivate',
		'capabilities.read',
		'rulesets.read', 'rulesets.create', 'rulesets.update', 'rulesets.publish')`); got != len(catalogNames) {
		t.Errorf("catalog permissions present = %d, want %d", got, len(catalogNames))
	}
	if got := selectCount(`SELECT count(*) FROM role_permissions rp
JOIN roles r ON r.id = rp.role_id
JOIN permissions p ON p.id = rp.permission_id
WHERE r.name = 'admin' AND p.name IN (
	'disciplines.read', 'disciplines.create', 'disciplines.update', 'disciplines.deactivate',
	'modalities.read', 'modalities.create', 'modalities.update', 'modalities.deactivate',
	'capabilities.read',
	'rulesets.read', 'rulesets.create', 'rulesets.update', 'rulesets.publish')`); got != len(catalogNames) {
		t.Errorf("admin grants for catalog permissions = %d, want %d", got, len(catalogNames))
	}
	// Existing grants stay intact.
	if got := selectCount(`
SELECT count(*) FROM role_permissions rp
JOIN roles r ON r.id = rp.role_id
JOIN permissions p ON p.id = rp.permission_id
WHERE r.name = 'user'`); got != 0 {
		t.Errorf("user permissions = %d, want 0", got)
	}

	if err := dropCatalogPermissions(ctx, db); err != nil {
		t.Fatalf("dropCatalogPermissions() error = %v", err)
	}
	if got := selectCount(`SELECT count(*) FROM permissions WHERE name IN (
		'disciplines.read', 'disciplines.create', 'disciplines.update', 'disciplines.deactivate',
		'modalities.read', 'modalities.create', 'modalities.update', 'modalities.deactivate',
		'capabilities.read',
		'rulesets.read', 'rulesets.create', 'rulesets.update', 'rulesets.publish')`); got != 0 {
		t.Errorf("catalog permissions after drop = %d, want 0", got)
	}
	if got := selectCount(`SELECT count(*) FROM permissions`); got != len(domain.Catalog())-len(catalogNames) {
		t.Errorf("permissions after drop = %d, want %d", got, len(domain.Catalog())-len(catalogNames))
	}
}
