package migrations

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

func registerRepairOrganizationNeighborhood(m *migrate.Migrations) {
	m.MustRegister(repairOrganizationNeighborhood, noopRepairOrganizationNeighborhood)
}

// repairOrganizationNeighborhood moves the neighborhood association from teams
// to institutions on databases where 20260114000000 already ran with the old
// shape. Bun never re-runs an applied migration, so the fix is a new,
// idempotent migration. Fresh databases already have the final shape.
func repairOrganizationNeighborhood(ctx context.Context, db *bun.DB) error {
	hasInstitutionNeighborhood, err := organizationColumnExists(ctx, db, "institutions", "neighborhood_id")
	if err != nil {
		return err
	}
	if !hasInstitutionNeighborhood {
		if _, err := db.ExecContext(ctx,
			`ALTER TABLE institutions ADD COLUMN neighborhood_id TEXT REFERENCES neighborhoods(id)`); err != nil {
			return fmt.Errorf("add institutions.neighborhood_id: %w", err)
		}
	}
	if _, err := db.ExecContext(ctx,
		`CREATE INDEX IF NOT EXISTS institutions_neighborhood_id_idx ON institutions (neighborhood_id)`); err != nil {
		return fmt.Errorf("index institutions.neighborhood_id: %w", err)
	}

	if _, err := db.ExecContext(ctx, `DROP INDEX IF EXISTS teams_neighborhood_id_idx`); err != nil {
		return fmt.Errorf("drop teams neighborhood index: %w", err)
	}
	hasTeamNeighborhood, err := organizationColumnExists(ctx, db, "teams", "neighborhood_id")
	if err != nil {
		return err
	}
	if !hasTeamNeighborhood {
		return nil
	}
	if _, err := db.ExecContext(ctx, `ALTER TABLE teams DROP COLUMN neighborhood_id`); err != nil {
		return fmt.Errorf("drop teams.neighborhood_id: %w", err)
	}
	return nil
}

// organizationColumnExists reports whether a table already has the column.
func organizationColumnExists(ctx context.Context, db *bun.DB, table, name string) (bool, error) {
	var count int
	if err := db.NewSelect().
		ColumnExpr("count(*)").
		TableExpr("pragma_table_info(?)", table).
		Where("name = ?", name).
		Scan(ctx, &count); err != nil {
		return false, fmt.Errorf("inspect %s columns: %w", table, err)
	}
	return count > 0, nil
}

// noopRepairOrganizationNeighborhood leaves the schema alone on rollback: the
// repair cannot tell which shape it found, and 20260114000000 owns its down.
func noopRepairOrganizationNeighborhood(context.Context, *bun.DB) error {
	return nil
}
