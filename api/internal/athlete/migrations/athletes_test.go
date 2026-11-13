package migrations

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	organizationmigrations "github.com/ailuracollective/sports/api/internal/organization/migrations"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
)

func TestAthleteSchemaAllowsOneOpenAffiliation(t *testing.T) {
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := sqlite.Migrate(ctx, db, organizationmigrations.Migrations()); err != nil {
		t.Fatalf("migrate organization: %v", err)
	}
	if err := sqlite.Migrate(ctx, db, Migrations()); err != nil {
		t.Fatalf("migrate athletes: %v", err)
	}

	now := time.Now().UTC()
	for _, statement := range []string{
		`INSERT INTO neighborhoods (id, name, created_at, updated_at) VALUES ('neighborhood-1', 'Centro', ?, ?)`,
		`INSERT INTO institutions (id, neighborhood_id, name, created_at, updated_at) VALUES ('institution-1', 'neighborhood-1', 'Club', ?, ?)`,
		`INSERT INTO athletes (id, first_name, last_name, birth_date, created_at, updated_at) VALUES ('athlete-1', 'Ada', '', '2010-08-15', ?, ?)`,
	} {
		if _, err := db.ExecContext(ctx, statement, now, now); err != nil {
			t.Fatalf("insert fixture: %v", err)
		}
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO athlete_affiliations (id, athlete_id, institution_id, start_date, created_at, updated_at)
VALUES ('affiliation-1', 'athlete-1', 'institution-1', '2026-01-01', ?, ?)`, now, now); err != nil {
		t.Fatalf("insert open affiliation: %v", err)
	}

	_, err = db.ExecContext(ctx,
		`INSERT INTO athlete_affiliations (id, athlete_id, institution_id, start_date, created_at, updated_at)
VALUES ('affiliation-2', 'athlete-1', 'institution-1', '2026-02-01', ?, ?)`, now, now)
	if !sqlite.IsConstraintViolation(err) {
		t.Errorf("second open affiliation error = %v, want a unique constraint violation", err)
	}
}

func TestAthleteSchemaIsIdempotent(t *testing.T) {
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := sqlite.Migrate(ctx, db, organizationmigrations.Migrations()); err != nil {
		t.Fatalf("migrate organization: %v", err)
	}
	if err := sqlite.Migrate(ctx, db, Migrations()); err != nil {
		t.Fatalf("migrate athletes: %v", err)
	}
	if err := createAthletes(ctx, db); err != nil {
		t.Fatalf("second createAthletes() error = %v", err)
	}
	if err := addAthleteDocument(ctx, db); err != nil {
		t.Fatalf("second addAthleteDocument() error = %v", err)
	}
}

func TestAthleteDocumentNumberIsUnique(t *testing.T) {
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := sqlite.Migrate(ctx, db, organizationmigrations.Migrations()); err != nil {
		t.Fatalf("migrate organization: %v", err)
	}
	if err := sqlite.Migrate(ctx, db, Migrations()); err != nil {
		t.Fatalf("migrate athletes: %v", err)
	}
	now := time.Now().UTC()
	if _, err := db.ExecContext(ctx,
		`INSERT INTO athletes (id, first_name, last_name, document_number, birth_date, created_at, updated_at)
VALUES ('athlete-1', 'Ada', '', '0102030405', '2010-08-15', ?, ?)`, now, now); err != nil {
		t.Fatalf("insert athlete: %v", err)
	}
	_, err = db.ExecContext(ctx,
		`INSERT INTO athletes (id, first_name, last_name, document_number, birth_date, created_at, updated_at)
VALUES ('athlete-2', 'Grace', '', '0102030405', '2011-02-02', ?, ?)`, now, now)
	if !sqlite.IsConstraintViolation(err) {
		t.Errorf("duplicate document error = %v, want a unique constraint violation", err)
	}
}
