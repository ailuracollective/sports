package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerRemoveNeighborhoodLifecycle(m *migrate.Migrations) {
	m.MustRegister(removeNeighborhoodLifecycle, noopRemoveNeighborhoodLifecycle)
}

// removeNeighborhoodLifecycle drops the neighborhood deactivation permission
// and the active column: neighborhoods always exist and have no lifecycle.
// It is idempotent.
func removeNeighborhoodLifecycle(ctx context.Context, db *bun.DB) error {
	for _, table := range []string{"role_permissions", "user_permissions"} {
		if _, err := db.ExecContext(ctx, `
DELETE FROM `+table+`
WHERE permission_id IN (
	SELECT id FROM permissions WHERE name = 'neighborhoods.deactivate'
)`); err != nil {
			return fmt.Errorf("ungrant neighborhood deactivate permission from %s: %w", table, err)
		}
	}
	if _, err := db.ExecContext(ctx,
		`DELETE FROM permissions WHERE name = 'neighborhoods.deactivate'`); err != nil {
		return fmt.Errorf("delete neighborhood deactivate permission: %w", err)
	}

	var hasActive int
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM pragma_table_info('neighborhoods') WHERE name = 'active'`).Scan(&hasActive); err != nil {
		return fmt.Errorf("inspect neighborhoods.active: %w", err)
	}
	if hasActive == 0 {
		return nil
	}
	if _, err := db.ExecContext(ctx, `ALTER TABLE neighborhoods DROP COLUMN active`); err != nil {
		return fmt.Errorf("drop neighborhoods.active: %w", err)
	}
	return nil
}

func noopRemoveNeighborhoodLifecycle(context.Context, *bun.DB) error {
	return nil
}
