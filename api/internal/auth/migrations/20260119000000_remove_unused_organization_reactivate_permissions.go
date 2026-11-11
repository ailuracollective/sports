package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerRemoveUnusedOrganizationReactivatePermissions(m *migrate.Migrations) {
	m.MustRegister(removeUnusedOrganizationReactivatePermissions, noopRemoveUnusedOrganizationReactivatePermissions)
}

// removeUnusedOrganizationReactivatePermissions drops neighborhood and team
// reactivation permissions seeded by an earlier version of 20260118. Only
// institutions have a reactivation lifecycle. It is idempotent.
func removeUnusedOrganizationReactivatePermissions(ctx context.Context, db *bun.DB) error {
	for _, table := range []string{"role_permissions", "user_permissions"} {
		if _, err := db.ExecContext(ctx, `
DELETE FROM `+table+`
WHERE permission_id IN (
	SELECT id FROM permissions WHERE name IN ('neighborhoods.reactivate', 'teams.reactivate')
)`); err != nil {
			return fmt.Errorf("ungrant unused organization reactivate permissions from %s: %w", table, err)
		}
	}
	if _, err := db.ExecContext(ctx, `
DELETE FROM permissions WHERE name IN ('neighborhoods.reactivate', 'teams.reactivate')`); err != nil {
		return fmt.Errorf("delete unused organization reactivate permissions: %w", err)
	}
	return nil
}

func noopRemoveUnusedOrganizationReactivatePermissions(context.Context, *bun.DB) error {
	return nil
}
