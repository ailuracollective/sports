// Package migrations defines the neighborhood, institution and team schema.
package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// Migrations returns the organization migrations. Bun derives each migration
// name from the file that registers it.
func Migrations() *migrate.Migrations {
	m := migrate.NewMigrations()
	registerOrganizations(m)
	registerRepairOrganizationNeighborhood(m)
	registerRequireInstitutionNeighborhood(m)
	registerTeamCrest(m)
	registerDropTeamCrestVersion(m)
	return m
}

func registerOrganizations(m *migrate.Migrations) {
	m.MustRegister(createOrganizations, dropOrganizations)
}

// createOrganizations adds the three identity tables. A team name is unique
// within its institution and compared case-insensitively, so the same team
// cannot be registered twice. An institution requires one neighborhood; a team
// belongs to one institution and has no direct neighborhood. Neighborhoods
// always exist, while institutions and teams can be deactivated.
func createOrganizations(ctx context.Context, db *bun.DB) error {
	if err := quarantineLegacyTeams(ctx, db); err != nil {
		return err
	}
	statements := []string{
		`CREATE TABLE IF NOT EXISTS neighborhoods (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMP NOT NULL,
    updated_at  TIMESTAMP NOT NULL
)`,
		`CREATE TABLE IF NOT EXISTS institutions (
    id              TEXT PRIMARY KEY,
    neighborhood_id TEXT NOT NULL REFERENCES neighborhoods(id),
    name            TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    active          INTEGER NOT NULL DEFAULT 1,
    created_at      TIMESTAMP NOT NULL,
    updated_at      TIMESTAMP NOT NULL
)`,
		`CREATE TABLE IF NOT EXISTS teams (
    id              TEXT PRIMARY KEY,
    institution_id  TEXT NOT NULL REFERENCES institutions(id),
    name            TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    active          INTEGER NOT NULL DEFAULT 1,
    created_at      TIMESTAMP NOT NULL,
    updated_at      TIMESTAMP NOT NULL
)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS teams_institution_name_key ON teams (institution_id, name COLLATE NOCASE)`,
		`CREATE INDEX IF NOT EXISTS teams_institution_id_idx ON teams (institution_id)`,
		`CREATE INDEX IF NOT EXISTS institutions_neighborhood_id_idx ON institutions (neighborhood_id)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("create organizations: %w", err)
		}
	}
	return nil
}

func dropOrganizations(ctx context.Context, db *bun.DB) error {
	for _, table := range []string{"teams", "institutions", "neighborhoods"} {
		if _, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS `+table); err != nil {
			return err
		}
	}
	return nil
}

// quarantineLegacyTeams renames a pre-existing teams table that does not have
// the owning institution column, so this migration can create the identity
// schema without destroying the old rows.
//
// shortcut: only one legacy table is quarantined; if teams_legacy already
// exists, rename it by hand before rerunning the migration.
func quarantineLegacyTeams(ctx context.Context, db *bun.DB) error {
	var hasInstitutionColumn int
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM pragma_table_info('teams') WHERE name = 'institution_id'`,
	).Scan(&hasInstitutionColumn); err != nil {
		return fmt.Errorf("inspect teams table: %w", err)
	}
	if hasInstitutionColumn > 0 {
		return nil
	}
	var exists int
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'teams'`,
	).Scan(&exists); err != nil {
		return fmt.Errorf("find legacy teams table: %w", err)
	}
	if exists == 0 {
		return nil
	}
	if _, err := db.ExecContext(ctx, `ALTER TABLE teams RENAME TO teams_legacy`); err != nil {
		return fmt.Errorf("quarantine legacy teams table: %w", err)
	}
	return nil
}
