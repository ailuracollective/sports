package migrations

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
)

func TestTeamsSchemaEnforcesOneNamePerInstitution(t *testing.T) {
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := sqlite.Migrate(ctx, db, Migrations()); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	now := time.Now().UTC()
	for _, statement := range []string{
		`INSERT INTO neighborhoods (id, name, created_at, updated_at) VALUES ('neighborhood-1', 'Centro', ?, ?)`,
		`INSERT INTO institutions (id, neighborhood_id, name, created_at, updated_at) VALUES ('institution-1', 'neighborhood-1', 'Club', ?, ?)`,
		`INSERT INTO teams (id, institution_id, name, created_at, updated_at) VALUES ('team-1', 'institution-1', 'Sub 14', ?, ?)`,
	} {
		if _, err := db.ExecContext(ctx, statement, now, now); err != nil {
			t.Fatalf("insert fixture: %v", err)
		}
	}
	_, err = db.ExecContext(ctx,
		`INSERT INTO teams (id, institution_id, name, created_at, updated_at) VALUES ('team-2', 'institution-1', 'sub 14', ?, ?)`,
		now, now)
	if !sqlite.IsConstraintViolation(err) {
		t.Errorf("duplicate team name error = %v, want a unique constraint violation", err)
	}
}

func TestMigrationQuarantinesLegacyTeams(t *testing.T) {
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()

	if _, err := db.ExecContext(ctx,
		`CREATE TABLE teams (id TEXT PRIMARY KEY, name TEXT NOT NULL, city TEXT NOT NULL)`); err != nil {
		t.Fatalf("create legacy teams: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO teams (id, name, city) VALUES ('legacy-1', 'Old', 'Quito')`); err != nil {
		t.Fatalf("insert legacy team: %v", err)
	}

	if err := sqlite.Migrate(ctx, db, Migrations()); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	var legacyName string
	if err := db.QueryRowContext(ctx, `SELECT name FROM teams_legacy WHERE id = 'legacy-1'`).Scan(&legacyName); err != nil {
		t.Fatalf("read legacy row: %v", err)
	}
	if legacyName != "Old" {
		t.Errorf("legacy name = %q, want preserved", legacyName)
	}
	var hasInstitutionColumn int
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM pragma_table_info('teams') WHERE name = 'institution_id'`).Scan(&hasInstitutionColumn); err != nil {
		t.Fatalf("inspect teams: %v", err)
	}
	if hasInstitutionColumn != 1 {
		t.Error("teams has no institution_id column after the migration")
	}
}

func TestRepairMovesNeighborhoodToInstitutions(t *testing.T) {
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()

	for _, statement := range []string{
		`CREATE TABLE neighborhoods (id TEXT PRIMARY KEY)`,
		`CREATE TABLE institutions (id TEXT PRIMARY KEY, neighborhood_id TEXT REFERENCES neighborhoods(id), name TEXT NOT NULL, description TEXT NOT NULL DEFAULT '', active INTEGER NOT NULL DEFAULT 1, created_at TIMESTAMP NOT NULL, updated_at TIMESTAMP NOT NULL)`,
		`CREATE TABLE teams (id TEXT PRIMARY KEY, institution_id TEXT NOT NULL, neighborhood_id TEXT REFERENCES neighborhoods(id), name TEXT NOT NULL)`,
		`CREATE INDEX teams_neighborhood_id_idx ON teams (neighborhood_id)`,
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("create old schema: %v", err)
		}
	}

	if err := repairOrganizationNeighborhood(ctx, db); err != nil {
		t.Fatalf("repairOrganizationNeighborhood() error = %v", err)
	}
	if err := requireInstitutionNeighborhood(ctx, db); err != nil {
		t.Fatalf("requireInstitutionNeighborhood() error = %v", err)
	}
	// A second run must not fail or duplicate work.
	if err := repairOrganizationNeighborhood(ctx, db); err != nil {
		t.Fatalf("second repairOrganizationNeighborhood() error = %v", err)
	}
	if err := requireInstitutionNeighborhood(ctx, db); err != nil {
		t.Fatalf("second requireInstitutionNeighborhood() error = %v", err)
	}

	var institutionHasNeighborhood, institutionNotNull, teamHasNeighborhood int
	if err := db.QueryRowContext(ctx,
		`SELECT count(*), coalesce(max("notnull"), 0) FROM pragma_table_info('institutions') WHERE name = 'neighborhood_id'`,
	).Scan(&institutionHasNeighborhood, &institutionNotNull); err != nil {
		t.Fatalf("inspect institutions: %v", err)
	}
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM pragma_table_info('teams') WHERE name = 'neighborhood_id'`,
	).Scan(&teamHasNeighborhood); err != nil {
		t.Fatalf("inspect teams: %v", err)
	}
	if institutionHasNeighborhood != 1 {
		t.Error("institutions has no neighborhood_id column after the repair")
	}
	if institutionNotNull != 1 {
		t.Error("institutions.neighborhood_id is still nullable after the repair")
	}
	if teamHasNeighborhood != 0 {
		t.Error("teams still has a neighborhood_id column after the repair")
	}
}

func TestRepairRejectsInstitutionWithoutNeighborhood(t *testing.T) {
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()

	for _, statement := range []string{
		`CREATE TABLE neighborhoods (id TEXT PRIMARY KEY)`,
		`CREATE TABLE institutions (id TEXT PRIMARY KEY, neighborhood_id TEXT REFERENCES neighborhoods(id), name TEXT NOT NULL)`,
		`CREATE TABLE teams (id TEXT PRIMARY KEY, institution_id TEXT NOT NULL, neighborhood_id TEXT REFERENCES neighborhoods(id), name TEXT NOT NULL)`,
		`INSERT INTO institutions (id, name) VALUES ('institution-1', 'Sin barrio')`,
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("create old schema: %v", err)
		}
	}

	if err := repairOrganizationNeighborhood(ctx, db); err != nil {
		t.Fatalf("repairOrganizationNeighborhood() error = %v", err)
	}
	if err := requireInstitutionNeighborhood(ctx, db); err == nil {
		t.Error("requireInstitutionNeighborhood() error = nil, want it to reject a missing neighborhood")
	}
}
