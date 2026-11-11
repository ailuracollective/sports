package migrations

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
)

func TestAddCatalogPermissionsIsIdempotent(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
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
	catalogNames := catalogPermissionNames()
	catalogIN := `'disciplines.read', 'disciplines.create', 'disciplines.update', 'disciplines.deactivate',
		'modalities.read', 'modalities.create', 'modalities.update', 'modalities.deactivate',
		'capabilities.read',
		'rulesets.read', 'rulesets.create', 'rulesets.update', 'rulesets.publish',
		'neighborhoods.read', 'neighborhoods.create', 'neighborhoods.update',
		'institutions.read', 'institutions.create', 'institutions.update', 'institutions.deactivate',
		'institutions.reactivate',
		'teams.read', 'teams.create', 'teams.update', 'teams.deactivate',
		'athletes.read', 'athletes.create', 'athletes.update', 'athletes.affiliations.manage'`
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
	if err := addOrganizationPermissions(ctx, db); err != nil {
		t.Fatalf("addOrganizationPermissions() error = %v", err)
	}
	if err := addOrganizationReactivatePermissions(ctx, db); err != nil {
		t.Fatalf("addOrganizationReactivatePermissions() error = %v", err)
	}
	if err := removeUnusedOrganizationReactivatePermissions(ctx, db); err != nil {
		t.Fatalf("removeUnusedOrganizationReactivatePermissions() error = %v", err)
	}
	if err := removeNeighborhoodLifecycle(ctx, db); err != nil {
		t.Fatalf("removeNeighborhoodLifecycle() error = %v", err)
	}
	if err := addAthletePermissions(ctx, db); err != nil {
		t.Fatalf("addAthletePermissions() error = %v", err)
	}
	// A second run must not duplicate or fail.
	if err := addCatalogPermissions(ctx, db); err != nil {
		t.Fatalf("second addCatalogPermissions() error = %v", err)
	}
	if err := addOrganizationPermissions(ctx, db); err != nil {
		t.Fatalf("second addOrganizationPermissions() error = %v", err)
	}
	if err := addOrganizationReactivatePermissions(ctx, db); err != nil {
		t.Fatalf("second addOrganizationReactivatePermissions() error = %v", err)
	}
	if err := removeUnusedOrganizationReactivatePermissions(ctx, db); err != nil {
		t.Fatalf("second removeUnusedOrganizationReactivatePermissions() error = %v", err)
	}
	if err := removeNeighborhoodLifecycle(ctx, db); err != nil {
		t.Fatalf("second removeNeighborhoodLifecycle() error = %v", err)
	}
	if err := addAthletePermissions(ctx, db); err != nil {
		t.Fatalf("second addAthletePermissions() error = %v", err)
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
	if got := selectCount(`SELECT count(*) FROM permissions WHERE name IN (` + catalogIN + `)`); got != len(catalogNames) {
		t.Errorf("catalog permissions present = %d, want %d", got, len(catalogNames))
	}
	if got := selectCount(`SELECT count(*) FROM role_permissions rp
JOIN roles r ON r.id = rp.role_id
JOIN permissions p ON p.id = rp.permission_id
WHERE r.name = 'admin' AND p.name IN (` + catalogIN + `)`); got != len(catalogNames) {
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

	// A direct user grant of a catalog permission must not survive the drop.
	var catalogID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM permissions WHERE name = 'disciplines.read'`).Scan(&catalogID); err != nil {
		t.Fatalf("find catalog permission: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO users (id) VALUES ('user-1')`); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO user_permissions (user_id, permission_id) VALUES ('user-1', ?)`, catalogID); err != nil {
		t.Fatalf("grant catalog permission to user: %v", err)
	}

	if err := dropCatalogPermissions(ctx, db); err != nil {
		t.Fatalf("dropCatalogPermissions() error = %v", err)
	}
	if err := dropOrganizationPermissions(ctx, db); err != nil {
		t.Fatalf("dropOrganizationPermissions() error = %v", err)
	}
	if err := dropOrganizationReactivatePermissions(ctx, db); err != nil {
		t.Fatalf("dropOrganizationReactivatePermissions() error = %v", err)
	}
	if err := dropAthletePermissions(ctx, db); err != nil {
		t.Fatalf("dropAthletePermissions() error = %v", err)
	}
	if got := selectCount(`SELECT count(*) FROM permissions WHERE name IN (` + catalogIN + `)`); got != 0 {
		t.Errorf("catalog permissions after drop = %d, want 0", got)
	}
	if got := selectCount(`SELECT count(*) FROM permissions`); got != len(domain.Catalog())-len(catalogNames) {
		t.Errorf("permissions after drop = %d, want %d", got, len(domain.Catalog())-len(catalogNames))
	}
	if got := selectCount(`SELECT count(*) FROM user_permissions WHERE permission_id = '` + catalogID + `'`); got != 0 {
		t.Errorf("catalog user_permissions after drop = %d, want 0", got)
	}
	if got := selectCount(`SELECT count(*) FROM role_permissions WHERE permission_id = '` + catalogID + `'`); got != 0 {
		t.Errorf("catalog role_permissions after drop = %d, want 0", got)
	}
}

// catalogPermissionNames returns the catalog permission names from the domain
// catalog, so a new catalog permission is automatically covered by the
// migration test instead of staying silent.
func catalogPermissionNames() []string {
	var names []string
	for _, seed := range domain.Catalog() {
		for _, prefix := range []string{"disciplines.", "modalities.", "capabilities.", "rulesets.", "neighborhoods.", "institutions.", "teams.", "athletes."} {
			if strings.HasPrefix(seed.Name, prefix) {
				names = append(names, seed.Name)
				break
			}
		}
	}
	return names
}
