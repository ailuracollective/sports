package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerDropAthletePhotoVersion(m *migrate.Migrations) {
	m.MustRegister(dropAthletePhotoVersion, restoreAthletePhotoVersion)
}

// dropAthletePhotoVersion removes the photo timestamp from the athlete table.
// Media now owns that version: an athlete can store a photo, a document and
// any future collection in one generic table.
func dropAthletePhotoVersion(ctx context.Context, db *bun.DB) error {
	exists, err := athleteColumnExists(ctx, db, "athletes", "photo_updated_at")
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	if _, err := db.ExecContext(ctx, `ALTER TABLE athletes DROP COLUMN photo_updated_at`); err != nil {
		return fmt.Errorf("drop athletes.photo_updated_at: %w", err)
	}
	return nil
}

func restoreAthletePhotoVersion(ctx context.Context, db *bun.DB) error {
	exists, err := athleteColumnExists(ctx, db, "athletes", "photo_updated_at")
	if err != nil {
		return err
	}
	if exists {
		return nil
	}
	if _, err := db.ExecContext(ctx, `ALTER TABLE athletes ADD COLUMN photo_updated_at TIMESTAMP`); err != nil {
		return fmt.Errorf("restore athletes.photo_updated_at: %w", err)
	}
	return nil
}
