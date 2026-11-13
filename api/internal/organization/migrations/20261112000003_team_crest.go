package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerTeamCrest(m *migrate.Migrations) {
	m.MustRegister(addTeamCrest, dropTeamCrest)
}

// addTeamCrest adds the version timestamp of the team crest. The object itself
// lives in the media bucket; the timestamp only invalidates signed URLs.
func addTeamCrest(ctx context.Context, db *bun.DB) error {
	exists, err := organizationColumnExists(ctx, db, "teams", "crest_updated_at")
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if _, err := db.ExecContext(ctx,
		`ALTER TABLE teams ADD COLUMN crest_updated_at TIMESTAMP`); err != nil {
		return fmt.Errorf("add teams.crest_updated_at: %w", err)
	}
	return nil
}

func dropTeamCrest(ctx context.Context, db *bun.DB) error {
	exists, err := organizationColumnExists(ctx, db, "teams", "crest_updated_at")
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	if _, err := db.ExecContext(ctx, `ALTER TABLE teams DROP COLUMN crest_updated_at`); err != nil {
		return fmt.Errorf("drop teams.crest_updated_at: %w", err)
	}
	return nil
}
