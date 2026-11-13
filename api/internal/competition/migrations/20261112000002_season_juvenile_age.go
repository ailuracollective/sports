package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerSeasonJuvenileAge(m *migrate.Migrations) {
	m.MustRegister(addSeasonJuvenileAge, dropSeasonJuvenileAge)
}

// addSeasonJuvenileAge adds the configurable maximum age that makes an athlete
// juvenile in a season. NULL means the season has not configured the rule.
func addSeasonJuvenileAge(ctx context.Context, db *bun.DB) error {
	exists, err := seasonColumnExists(ctx, db, "seasons", "juvenile_max_age")
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if _, err := db.ExecContext(ctx,
		`ALTER TABLE seasons ADD COLUMN juvenile_max_age INTEGER`); err != nil {
		return fmt.Errorf("add seasons.juvenile_max_age: %w", err)
	}
	return nil
}

func dropSeasonJuvenileAge(ctx context.Context, db *bun.DB) error {
	exists, err := seasonColumnExists(ctx, db, "seasons", "juvenile_max_age")
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	if _, err := db.ExecContext(ctx, `ALTER TABLE seasons DROP COLUMN juvenile_max_age`); err != nil {
		return fmt.Errorf("drop seasons.juvenile_max_age: %w", err)
	}
	return nil
}
