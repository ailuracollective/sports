// Package migrations defines the athlete identity and affiliation schema.
package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// Migrations returns the athlete migrations. Bun derives each migration name
// from the file that registers it.
func Migrations() *migrate.Migrations {
	m := migrate.NewMigrations()
	m.MustRegister(createAthletes, dropAthletes)
	registerAddAthleteDocument(m)
	registerTeamAthletes(m)
	registerAthleteProfile(m)
	registerDropAthletePhotoVersion(m)
	return m
}

// createAthletes adds the athlete identity and its institutional periods. The
// partial unique index keeps at most one open period per athlete; the
// admissibility of a new period against history is enforced by the use case.
func createAthletes(ctx context.Context, db *bun.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS athletes (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    birth_date TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
)`,
		`CREATE TABLE IF NOT EXISTS athlete_affiliations (
    id             TEXT PRIMARY KEY,
    athlete_id     TEXT NOT NULL REFERENCES athletes(id),
    institution_id TEXT NOT NULL REFERENCES institutions(id),
    start_date     TEXT NOT NULL,
    end_date       TEXT,
    created_at     TIMESTAMP NOT NULL,
    updated_at     TIMESTAMP NOT NULL
)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS athlete_affiliations_open_key ON athlete_affiliations (athlete_id) WHERE end_date IS NULL`,
		`CREATE INDEX IF NOT EXISTS athlete_affiliations_athlete_start_idx ON athlete_affiliations (athlete_id, start_date)`,
		`CREATE INDEX IF NOT EXISTS athlete_affiliations_institution_id_idx ON athlete_affiliations (institution_id)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("create athletes: %w", err)
		}
	}
	return nil
}

func dropAthletes(ctx context.Context, db *bun.DB) error {
	for _, table := range []string{"athlete_affiliations", "athletes"} {
		if _, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS `+table); err != nil {
			return err
		}
	}
	return nil
}
