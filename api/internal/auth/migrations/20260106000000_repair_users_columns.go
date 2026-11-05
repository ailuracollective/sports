package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerRepairUsersColumns(m *migrate.Migrations) {
	m.MustRegister(repairUsersColumns, noopRepairUsersColumns)
}

// repairUsersColumns restores account columns that an earlier version of the
// 20260104 migration did not add before Bun recorded it as applied. Bun never
// re-runs an applied migration, so the fix is a new, idempotent migration.
// Fresh databases already have both columns and skip the ALTERs.
func repairUsersColumns(ctx context.Context, db *bun.DB) error {
	columns := []struct {
		name       string
		definition string
	}{
		{name: "token_version", definition: "INTEGER NOT NULL DEFAULT 0"},
		{name: "role", definition: "TEXT NOT NULL DEFAULT 'user'"},
	}

	for _, column := range columns {
		exists, err := usersColumnExists(ctx, db, column.name)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if _, err := db.ExecContext(ctx,
			fmt.Sprintf("ALTER TABLE users ADD COLUMN %s %s", column.name, column.definition)); err != nil {
			return fmt.Errorf("add users.%s: %w", column.name, err)
		}
	}
	return nil
}

// usersColumnExists reports whether the users table already has the column.
func usersColumnExists(ctx context.Context, db *bun.DB, name string) (bool, error) {
	var count int
	if err := db.NewSelect().
		ColumnExpr("count(*)").
		TableExpr("pragma_table_info(?)", "users").
		Where("name = ?", name).
		Scan(ctx, &count); err != nil {
		return false, fmt.Errorf("inspect users columns: %w", err)
	}
	return count > 0, nil
}

// noopRepairUsersColumns leaves the schema alone on rollback: the repair cannot
// tell whether it added a column, and 20260104/20260105 own their own downs.
func noopRepairUsersColumns(context.Context, *bun.DB) error {
	return nil
}
