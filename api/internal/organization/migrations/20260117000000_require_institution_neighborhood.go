package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerRequireInstitutionNeighborhood(m *migrate.Migrations) {
	m.MustRegister(requireInstitutionNeighborhood, noopRequireInstitutionNeighborhood)
}

// requireInstitutionNeighborhood makes the institution neighborhood required
// on databases where an earlier migration added it as nullable. Bun never
// re-runs an applied migration, so the constraint change is a new migration.
// Fresh databases already create the column as NOT NULL.
func requireInstitutionNeighborhood(ctx context.Context, db *bun.DB) error {
	nullable, err := organizationColumnNullable(ctx, db, "institutions", "neighborhood_id")
	if err != nil {
		return err
	}
	if !nullable {
		return nil
	}
	if err := rebuildInstitutionsWithRequiredNeighborhood(ctx, db); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx,
		`CREATE INDEX IF NOT EXISTS institutions_neighborhood_id_idx ON institutions (neighborhood_id)`); err != nil {
		return fmt.Errorf("index institutions.neighborhood_id: %w", err)
	}
	return nil
}

// rebuildInstitutionsWithRequiredNeighborhood recreates institutions so the
// neighborhood column becomes NOT NULL. SQLite cannot alter nullability in
// place. Existing institutions without a neighborhood stop the migration
// instead of being silently dropped.
func rebuildInstitutionsWithRequiredNeighborhood(ctx context.Context, db *bun.DB) error {
	var missing int
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM institutions WHERE neighborhood_id IS NULL`).Scan(&missing); err != nil {
		return fmt.Errorf("count institutions without neighborhood: %w", err)
	}
	if missing > 0 {
		return fmt.Errorf("institutions without a neighborhood must be assigned one before migrating")
	}

	statements := []string{
		`DROP TABLE IF EXISTS institutions_new`,
		`CREATE TABLE institutions_new (
    id              TEXT PRIMARY KEY,
    neighborhood_id TEXT NOT NULL REFERENCES neighborhoods(id),
    name            TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    active          INTEGER NOT NULL DEFAULT 1,
    created_at      TIMESTAMP NOT NULL,
    updated_at      TIMESTAMP NOT NULL
)`,
		`INSERT INTO institutions_new (id, neighborhood_id, name, description, active, created_at, updated_at)
SELECT id, neighborhood_id, name, description, active, created_at, updated_at FROM institutions`,
		`DROP TABLE institutions`,
		`ALTER TABLE institutions_new RENAME TO institutions`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("rebuild institutions with required neighborhood: %w", err)
		}
	}
	return nil
}

// organizationColumnNullable reports whether a table column allows null.
func organizationColumnNullable(ctx context.Context, db *bun.DB, table, name string) (bool, error) {
	var notNull int
	if err := db.QueryRowContext(ctx,
		`SELECT "notnull" FROM pragma_table_info(?) WHERE name = ?`, table, name,
	).Scan(&notNull); err != nil {
		return false, fmt.Errorf("inspect %s.%s nullability: %w", table, name, err)
	}
	return notNull == 0, nil
}

// noopRequireInstitutionNeighborhood leaves the schema alone on rollback: the
// repair cannot tell which shape it found, and 20260114000000 owns its down.
func noopRequireInstitutionNeighborhood(context.Context, *bun.DB) error {
	return nil
}
