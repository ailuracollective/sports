package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerAthleteProfile(m *migrate.Migrations) {
	m.MustRegister(addAthleteProfile, dropAthleteProfile)
}

// addAthleteProfile replaces the single display name with first and last names
// and adds the photo version timestamp. Existing names are intentionally not
// split: the product decision was a clean replacement, so staff re-enter them.
func addAthleteProfile(ctx context.Context, db *bun.DB) error {
	for _, column := range []struct {
		name       string
		definition string
	}{
		{name: "first_name", definition: `ALTER TABLE athletes ADD COLUMN first_name TEXT NOT NULL DEFAULT ''`},
		{name: "last_name", definition: `ALTER TABLE athletes ADD COLUMN last_name TEXT NOT NULL DEFAULT ''`},
		{name: "photo_updated_at", definition: `ALTER TABLE athletes ADD COLUMN photo_updated_at TIMESTAMP`},
	} {
		exists, err := athleteColumnExists(ctx, db, "athletes", column.name)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if _, err := db.ExecContext(ctx, column.definition); err != nil {
			return fmt.Errorf("add athletes.%s: %w", column.name, err)
		}
	}
	exists, err := athleteColumnExists(ctx, db, "athletes", "name")
	if err != nil {
		return err
	}
	if exists {
		if _, err := db.ExecContext(ctx, `ALTER TABLE athletes DROP COLUMN name`); err != nil {
			return fmt.Errorf("drop athletes.name: %w", err)
		}
	}
	return nil
}

func dropAthleteProfile(ctx context.Context, db *bun.DB) error {
	exists, err := athleteColumnExists(ctx, db, "athletes", "name")
	if err != nil {
		return err
	}
	if !exists {
		if _, err := db.ExecContext(ctx, `ALTER TABLE athletes ADD COLUMN name TEXT NOT NULL DEFAULT ''`); err != nil {
			return fmt.Errorf("restore athletes.name: %w", err)
		}
	}
	for _, name := range []string{"photo_updated_at", "last_name", "first_name"} {
		exists, err := athleteColumnExists(ctx, db, "athletes", name)
		if err != nil {
			return err
		}
		if !exists {
			continue
		}
		if _, err := db.ExecContext(ctx, `ALTER TABLE athletes DROP COLUMN `+name); err != nil {
			return fmt.Errorf("drop athletes.%s: %w", name, err)
		}
	}
	return nil
}
