package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerDropTeamCrestVersion(m *migrate.Migrations) {
	m.MustRegister(dropTeamCrestVersion, restoreTeamCrestVersion)
}

// dropTeamCrestVersion removes the crest timestamp from the team table. Media
// now owns that version for every file of the team.
func dropTeamCrestVersion(ctx context.Context, db *bun.DB) error {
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

func restoreTeamCrestVersion(ctx context.Context, db *bun.DB) error {
	exists, err := organizationColumnExists(ctx, db, "teams", "crest_updated_at")
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if _, err := db.ExecContext(ctx, `ALTER TABLE teams ADD COLUMN crest_updated_at TIMESTAMP`); err != nil {
		return fmt.Errorf("restore teams.crest_updated_at: %w", err)
	}
	return nil
}
