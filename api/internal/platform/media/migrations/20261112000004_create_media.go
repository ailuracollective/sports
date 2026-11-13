// Package migrations defines the shared media schema.
package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// Migrations returns the media migrations. Bun derives each migration name
// from the file that registers it.
func Migrations() *migrate.Migrations {
	m := migrate.NewMigrations()
	m.MustRegister(createMedia, dropMedia)
	return m
}

// createMedia adds the generic file table. The owner is polymorphic on purpose:
// an athlete photo, a team crest and a future document all point here without
// the media library knowing their slices. The unique index keeps one file per
// owner and collection.
func createMedia(ctx context.Context, db *bun.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS media (
    id         TEXT PRIMARY KEY,
    owner_type TEXT NOT NULL,
    owner_id   TEXT NOT NULL,
    collection TEXT NOT NULL,
    disk       TEXT NOT NULL,
    path       TEXT NOT NULL,
    file_name  TEXT NOT NULL DEFAULT '',
    mime_type  TEXT NOT NULL,
    size       INTEGER NOT NULL,
    width      INTEGER NOT NULL DEFAULT 0,
    height     INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS media_owner_collection_key ON media (owner_type, owner_id, collection)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS media_path_key ON media (disk, path)`,
		`CREATE INDEX IF NOT EXISTS media_owner_idx ON media (owner_type, owner_id)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("create media: %w", err)
		}
	}
	return nil
}

func dropMedia(ctx context.Context, db *bun.DB) error {
	if _, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS media`); err != nil {
		return fmt.Errorf("drop media: %w", err)
	}
	return nil
}
