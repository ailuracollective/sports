// Package migrations defines the ruleset storage schema.
package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// Migrations returns the ruleset migrations. Bun derives each migration
// name from the file that registers it.
func Migrations() *migrate.Migrations {
	m := migrate.NewMigrations()
	registerRulesets(m)
	registerTransitions(m)
	return m
}

func registerRulesets(m *migrate.Migrations) {
	m.MustRegister(createRulesets, dropRulesets)
}

// createRulesets adds the ruleset tables. Unique indexes are named,
// standalone statements, like the catalog indexes. State is text, not a
// lifecycle: moves between states belong to #17, so only the storage is
// pinned here.
func createRulesets(ctx context.Context, db *bun.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS rulesets (
    id          TEXT PRIMARY KEY,
    modality_id TEXT NOT NULL REFERENCES modalities(id),
    code        TEXT NOT NULL,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMP NOT NULL,
    updated_at  TIMESTAMP NOT NULL
)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS rulesets_modality_code_key ON rulesets (modality_id, code)`,
		`CREATE TABLE IF NOT EXISTS ruleset_versions (
    id             TEXT PRIMARY KEY,
    ruleset_id     TEXT NOT NULL REFERENCES rulesets(id),
    revision       INTEGER NOT NULL,
    state          TEXT NOT NULL CHECK (state IN ('draft', 'validated', 'published', 'superseded')),
    version        INTEGER NOT NULL DEFAULT 1,
    created_by     TEXT NOT NULL DEFAULT '',
    published_by   TEXT NOT NULL DEFAULT '',
    published_at   TIMESTAMP,
    created_at     TIMESTAMP NOT NULL,
    updated_at     TIMESTAMP NOT NULL
)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS ruleset_versions_revision_key ON ruleset_versions (ruleset_id, revision)`,
		`CREATE TABLE IF NOT EXISTS ruleset_version_capabilities (
    ruleset_version_id TEXT NOT NULL REFERENCES ruleset_versions(id),
    capability_code    TEXT NOT NULL,
    capability_version INTEGER NOT NULL,
    parameters         TEXT NOT NULL DEFAULT '{}',
    PRIMARY KEY (ruleset_version_id, capability_code)
)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("create rulesets: %w", err)
		}
	}
	return nil
}

func dropRulesets(ctx context.Context, db *bun.DB) error {
	statements := []string{
		`DROP TABLE IF EXISTS ruleset_version_capabilities`,
		`DROP TABLE IF EXISTS ruleset_versions`,
		`DROP TABLE IF EXISTS rulesets`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("drop rulesets: %w", err)
		}
	}
	return nil
}
