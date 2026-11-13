// Package migrations defines the competition schema.
package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerSeasonDates(m *migrate.Migrations) {
	m.MustRegister(addSeasonDates, dropSeasonDates)
}

func addSeasonDates(ctx context.Context, db *bun.DB) error {
	for _, column := range []struct {
		name       string
		definition string
	}{
		{name: "start_date", definition: `ALTER TABLE seasons ADD COLUMN start_date TEXT NOT NULL DEFAULT ''`},
		{name: "end_date", definition: `ALTER TABLE seasons ADD COLUMN end_date TEXT NOT NULL DEFAULT ''`},
	} {
		exists, err := seasonColumnExists(ctx, db, "seasons", column.name)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if _, err := db.ExecContext(ctx, column.definition); err != nil {
			return fmt.Errorf("add seasons.%s: %w", column.name, err)
		}
	}
	return nil
}

func dropSeasonDates(ctx context.Context, db *bun.DB) error {
	for _, name := range []string{"end_date", "start_date"} {
		exists, err := seasonColumnExists(ctx, db, "seasons", name)
		if err != nil {
			return err
		}
		if !exists {
			continue
		}
		if _, err := db.ExecContext(ctx, `ALTER TABLE seasons DROP COLUMN `+name); err != nil {
			return fmt.Errorf("drop seasons.%s: %w", name, err)
		}
	}
	return nil
}

func seasonColumnExists(ctx context.Context, db *bun.DB, table, column string) (bool, error) {
	return columnExists(ctx, db, table, column)
}

func columnExists(ctx context.Context, db *bun.DB, table, column string) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, table, column).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
