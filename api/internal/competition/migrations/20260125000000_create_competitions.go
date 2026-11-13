// Package migrations defines the competition schema.
package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// Migrations is part of the competition adapter.
func Migrations() *migrate.Migrations {
	m := migrate.NewMigrations()
	m.MustRegister(createCompetitions, dropCompetitions)
	registerSeasonDates(m)
	registerSeasonJuvenileAge(m)
	return m
}

func createCompetitions(ctx context.Context, db *bun.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS seasons (
    id                 TEXT PRIMARY KEY,
    name               TEXT NOT NULL,
    age_reference_date TEXT NOT NULL,
    created_at         TIMESTAMP NOT NULL,
    updated_at         TIMESTAMP NOT NULL
)`,
		`CREATE TABLE IF NOT EXISTS championships (
    id         TEXT PRIMARY KEY,
    season_id  TEXT NOT NULL REFERENCES seasons(id),
    name       TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
)`,
		`CREATE TABLE IF NOT EXISTS competitions (
    id                  TEXT PRIMARY KEY,
    championship_id     TEXT NOT NULL REFERENCES championships(id),
    modality_id         TEXT NOT NULL REFERENCES modalities(id),
    ruleset_version_id  TEXT NOT NULL REFERENCES ruleset_versions(id),
    name                TEXT NOT NULL,
    policy              TEXT NOT NULL,
    created_at          TIMESTAMP NOT NULL,
    updated_at          TIMESTAMP NOT NULL
)`,
		`CREATE INDEX IF NOT EXISTS championships_season_id_idx ON championships (season_id)`,
		`CREATE INDEX IF NOT EXISTS competitions_championship_id_idx ON competitions (championship_id)`,
	}
	for _, s := range statements {
		if _, err := db.ExecContext(ctx, s); err != nil {
			return fmt.Errorf("create competitions: %w", err)
		}
	}
	return nil
}

func dropCompetitions(ctx context.Context, db *bun.DB) error {
	for _, t := range []string{"competitions", "championships", "seasons"} {
		if _, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS `+t); err != nil {
			return err
		}
	}
	return nil
}
