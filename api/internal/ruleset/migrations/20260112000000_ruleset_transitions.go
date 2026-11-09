package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

// registerTransitions is called from the create file so Bun names the
// migration after this file's timestamp prefix.
func registerTransitions(m *migrate.Migrations) {
	m.MustRegister(createTransitions, dropTransitions)
}

// createTransitions adds the append-only audit log for revision lifecycle
// moves. One row per transition says who fired which event, from and to
// which state, and when, so the history of a revision survives later
// rewrites of its current state. The index is named and standalone, like
// the ruleset indexes.
func createTransitions(ctx context.Context, db *bun.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS ruleset_version_transitions (
    id                      INTEGER PRIMARY KEY AUTOINCREMENT,
    ruleset_version_id      TEXT NOT NULL REFERENCES ruleset_versions(id),
    from_state              TEXT NOT NULL,
    to_state                TEXT NOT NULL,
    event                   TEXT NOT NULL,
    actor                   TEXT NOT NULL DEFAULT '',
    created_at              TIMESTAMP NOT NULL
)`,
		`CREATE INDEX IF NOT EXISTS ruleset_version_transitions_version_key ON ruleset_version_transitions (ruleset_version_id, id)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("create ruleset transitions: %w", err)
		}
	}
	return nil
}

func dropTransitions(ctx context.Context, db *bun.DB) error {
	_, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS ruleset_version_transitions`)
	return err
}
