package adapter

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/athlete/domain"
	athletemigrations "github.com/ailuracollective/sports/api/internal/athlete/migrations"
	organizationmigrations "github.com/ailuracollective/sports/api/internal/organization/migrations"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	mediamigrations "github.com/ailuracollective/sports/api/internal/platform/media/migrations"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

func newTestDB(t *testing.T) *bun.DB {
	t.Helper()
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := sqlite.Migrate(ctx, db, organizationmigrations.Migrations()); err != nil {
		t.Fatalf("migrate organization: %v", err)
	}
	if err := sqlite.Migrate(ctx, db, athletemigrations.Migrations()); err != nil {
		t.Fatalf("migrate athletes: %v", err)
	}
	if err := sqlite.Migrate(ctx, db, mediamigrations.Migrations()); err != nil {
		t.Fatalf("migrate media: %v", err)
	}
	return db
}

func testAthlete(id, name, birthDate string, at time.Time) domain.Athlete {
	firstName, lastName, _ := strings.Cut(name, " ")
	return domain.Athlete{
		ID:             id,
		FirstName:      firstName,
		LastName:       lastName,
		DocumentNumber: "doc-" + id,
		BirthDate:      birthDate,
		CreatedAt:      at,
		UpdatedAt:      at,
	}
}

func testAffiliation(id, athleteID, institutionID, startDate string, at time.Time) domain.Affiliation {
	return domain.Affiliation{
		ID:            id,
		AthleteID:     athleteID,
		InstitutionID: institutionID,
		StartDate:     startDate,
		CreatedAt:     at,
		UpdatedAt:     at,
	}
}

func seedInstitutions(t *testing.T, db *bun.DB) {
	t.Helper()
	now := time.Now().UTC()
	for _, statement := range []string{
		`INSERT INTO neighborhoods (id, name, created_at, updated_at) VALUES ('neighborhood-1', 'Centro', ?, ?)`,
		`INSERT INTO institutions (id, neighborhood_id, name, created_at, updated_at) VALUES ('institution-1', 'neighborhood-1', 'Club', ?, ?)`,
		`INSERT INTO institutions (id, neighborhood_id, name, active, created_at, updated_at) VALUES ('institution-2', 'neighborhood-1', 'Escuela', 0, ?, ?)`,
		`INSERT INTO teams (id, institution_id, name, created_at, updated_at) VALUES ('team-1', 'institution-1', 'Sub 14', ?, ?)`,
	} {
		if _, err := db.ExecContext(context.Background(), statement, now, now); err != nil {
			t.Fatalf("seed institutions: %v", err)
		}
	}
}

func TestAthleteRepositoryRoundTrip(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 11, 10, 0, 0, 0, time.UTC)
	athletes := NewAthleteRepository(db)
	if err := athletes.Create(ctx, testAthlete("athlete-1", "Ada", "2010-08-15", at)); err != nil {
		t.Fatalf("create athlete: %v", err)
	}

	got, err := athletes.ByID(ctx, "athlete-1")
	if err != nil {
		t.Fatalf("ByID() error = %v", err)
	}
	if got.FullName() != "Ada" || got.BirthDate != "2010-08-15" || got.DocumentNumber != "doc-athlete-1" {
		t.Errorf("ByID() = %+v, want the stored identity", got)
	}

	updated, err := athletes.Update(ctx, "athlete-1", "Ada", "Lovelace", "doc-athlete-2", true, "2010-08-16", at.Add(time.Hour))
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.FullName() != "Ada Lovelace" || updated.BirthDate != "2010-08-16" ||
		updated.DocumentNumber != "doc-athlete-2" || !updated.Foreigner {
		t.Errorf("Update() = %+v, want the new values", updated)
	}
	if _, err := athletes.ByID(ctx, "missing"); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("ByID(missing) error = %v, want apperr.ErrNotFound", err)
	}
}

func TestAthleteRepositoryListsSummaries(t *testing.T) {
	db := newTestDB(t)
	seedInstitutions(t, db)
	ctx := context.Background()
	at := time.Date(2026, 11, 11, 10, 0, 0, 0, time.UTC)
	athletes := NewAthleteRepository(db)
	affiliations := NewAffiliationRepository(db)
	for _, athlete := range []domain.Athlete{
		testAthlete("athlete-1", "Ada Lovelace", "2010-08-15", at),
		testAthlete("athlete-2", "Grace Hopper", "2011-12-09", at.Add(time.Hour)),
	} {
		if err := athletes.Create(ctx, athlete); err != nil {
			t.Fatalf("create athlete %s: %v", athlete.ID, err)
		}
	}
	if err := affiliations.Assign(ctx, testAffiliation("affiliation-1", "athlete-1", "institution-1", "2026-01-01", at)); err != nil {
		t.Fatalf("assign affiliation: %v", err)
	}
	if err := NewTeamRosterRepository(db).Add(ctx, "team-1", []string{"athlete-1"}, at); err != nil {
		t.Fatalf("add roster: %v", err)
	}

	list, total, err := athletes.ListSummaries(ctx, query.Page{Number: 1, Size: 100}, nil, nil)
	if err != nil {
		t.Fatalf("ListSummaries() error = %v", err)
	}
	if total != 2 || len(list) != 2 {
		t.Fatalf("list = %d (total %d), want 2", len(list), total)
	}
	byID := map[string]domain.AthleteSummary{}
	for _, athlete := range list {
		byID[athlete.ID] = athlete
	}
	if got := byID["athlete-1"]; got.InstitutionName != "Club" || got.TeamName != "Sub 14" {
		t.Errorf("athlete-1 summary = %+v, want Club / Sub 14", got)
	}
	if got := byID["athlete-2"]; got.InstitutionName != "" || got.TeamName != "" {
		t.Errorf("athlete-2 summary = %+v, want no institution or team", got)
	}

	for name, filters := range map[string][]query.Filter{
		"search":              {{Field: "search", Value: "ada"}},
		"institution":         {{Field: "institution_id", Value: "institution-1"}},
		"team":                {{Field: "team_id", Value: "team-1"}},
		"active":              {{Field: "affiliation", Value: "active"}},
		"without-affiliation": {{Field: "affiliation", Value: "none"}},
	} {
		page, pageTotal, err := athletes.ListSummaries(ctx, query.Page{Number: 1, Size: 100}, nil, filters)
		if err != nil {
			t.Fatalf("ListSummaries(%s) error = %v", name, err)
		}
		if pageTotal != 1 || len(page) != 1 {
			t.Errorf("ListSummaries(%s) = %d (total %d), want 1", name, len(page), pageTotal)
		}
	}
}

func TestAffiliationRepositoryKeepsHistoryAndOneOpenPeriod(t *testing.T) {
	db := newTestDB(t)
	seedInstitutions(t, db)
	ctx := context.Background()
	at := time.Date(2026, 11, 11, 10, 0, 0, 0, time.UTC)
	athletes := NewAthleteRepository(db)
	affiliations := NewAffiliationRepository(db)
	if err := athletes.Create(ctx, testAthlete("athlete-1", "Ada", "2010-08-15", at)); err != nil {
		t.Fatalf("create athlete: %v", err)
	}

	if err := affiliations.Assign(ctx, testAffiliation("affiliation-1", "athlete-1", "institution-1", "2026-01-01", at)); err != nil {
		t.Fatalf("assign first affiliation: %v", err)
	}
	if err := affiliations.Assign(ctx, testAffiliation("affiliation-2", "athlete-1", "institution-1", "2026-06-01", at.Add(time.Hour))); err != nil {
		t.Fatalf("assign second affiliation: %v", err)
	}

	history, total, err := affiliations.ListByAthlete(ctx, "athlete-1", query.Page{Number: 1, Size: 10}, nil)
	if err != nil {
		t.Fatalf("ListByAthlete() error = %v", err)
	}
	if total != 2 || len(history) != 2 {
		t.Fatalf("history = %d (total %d), want 2 periods", len(history), total)
	}
	if history[0].EndDate == nil || *history[0].EndDate != "2026-05-31" {
		t.Errorf("first period end = %v, want 2026-05-31", history[0].EndDate)
	}
	if history[1].EndDate != nil {
		t.Errorf("second period end = %v, want an open period", *history[1].EndDate)
	}

	if err := affiliations.Assign(ctx, testAffiliation("affiliation-3", "athlete-1", "institution-1", "2026-02-01", at)); !errors.Is(err, apperr.ErrConflict) {
		t.Errorf("overlapping assignment error = %v, want apperr.ErrConflict", err)
	}

	if _, err := affiliations.End(ctx, "athlete-1", "affiliation-2", "2026-12-31", at); err != nil {
		t.Fatalf("End() error = %v", err)
	}
	if _, err := affiliations.End(ctx, "athlete-1", "affiliation-2", "2026-12-31", at); !errors.Is(err, apperr.ErrConflict) {
		t.Errorf("second End() error = %v, want apperr.ErrConflict", err)
	}
	if _, err := affiliations.End(ctx, "other-athlete", "affiliation-2", "2026-12-31", at); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("End() of another athlete's period error = %v, want apperr.ErrNotFound", err)
	}
}

func TestInstitutionCatalogChecksLifecycle(t *testing.T) {
	db := newTestDB(t)
	seedInstitutions(t, db)
	catalog := NewInstitutionCatalog(db)
	ctx := context.Background()

	if err := catalog.ActiveInstitution(ctx, "institution-1"); err != nil {
		t.Errorf("ActiveInstitution(active) error = %v", err)
	}
	if err := catalog.ActiveInstitution(ctx, "institution-2"); !errors.Is(err, apperr.ErrConflict) {
		t.Errorf("ActiveInstitution(inactive) error = %v, want apperr.ErrConflict", err)
	}
	if err := catalog.ActiveInstitution(ctx, "missing"); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("ActiveInstitution(missing) error = %v, want apperr.ErrNotFound", err)
	}
}

func TestTeamRosterKeepsCurrentAthletes(t *testing.T) {
	db := newTestDB(t)
	seedInstitutions(t, db)
	ctx := context.Background()
	at := time.Date(2026, 11, 11, 10, 0, 0, 0, time.UTC)
	athletes := NewAthleteRepository(db)
	roster := NewTeamRosterRepository(db)
	if err := athletes.Create(ctx, testAthlete("athlete-1", "Ada", "2010-08-15", at)); err != nil {
		t.Fatalf("create athlete: %v", err)
	}

	team, err := NewTeamCatalog(db).ActiveTeamInstitution(ctx, "team-1")
	if err != nil {
		t.Fatalf("ActiveTeamInstitution() error = %v", err)
	}
	if team != "institution-1" {
		t.Errorf("team institution = %q, want institution-1", team)
	}

	if err := roster.Add(ctx, "team-1", []string{"athlete-1"}, at); err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if err := roster.Add(ctx, "team-1", []string{"athlete-1"}, at); err != nil {
		t.Fatalf("second Add() error = %v", err)
	}
	list, total, err := roster.ListByTeam(ctx, "team-1", query.Page{Number: 1, Size: 10}, nil, nil)
	if err != nil {
		t.Fatalf("ListByTeam() error = %v", err)
	}
	if total != 1 || len(list) != 1 || list[0].ID != "athlete-1" {
		t.Errorf("roster = %+v (total %d), want athlete-1", list, total)
	}
	if _, _, err := roster.ListByTeam(ctx, "missing", query.Page{Number: 1, Size: 10}, nil, nil); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("ListByTeam(missing) error = %v, want apperr.ErrNotFound", err)
	}
}
