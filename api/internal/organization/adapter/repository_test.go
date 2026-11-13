package adapter

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	athletemigrations "github.com/ailuracollective/sports/api/internal/athlete/migrations"
	"github.com/ailuracollective/sports/api/internal/organization/domain"
	"github.com/ailuracollective/sports/api/internal/organization/migrations"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

func newTestDB(t *testing.T) *bun.DB {
	t.Helper()
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := sqlite.Migrate(context.Background(), db, migrations.Migrations()); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	if err := sqlite.Migrate(context.Background(), db, athletemigrations.Migrations()); err != nil {
		t.Fatalf("migrate athlete database: %v", err)
	}
	return db
}

func testNeighborhood(id, name string, at time.Time) domain.Neighborhood {
	return domain.Neighborhood{ID: id, Name: name, CreatedAt: at, UpdatedAt: at}
}

func testInstitution(id, neighborhoodID, name string, at time.Time) domain.Institution {
	return domain.Institution{
		ID:             id,
		NeighborhoodID: neighborhoodID,
		Name:           name,
		Active:         true,
		CreatedAt:      at,
		UpdatedAt:      at,
	}
}

func testTeam(id, institutionID, name string, at time.Time) domain.Team {
	return domain.Team{
		ID:            id,
		InstitutionID: institutionID,
		Name:          name,
		Active:        true,
		CreatedAt:     at,
		UpdatedAt:     at,
	}
}

func TestTeamRepositoryRoundTripAndUniqueName(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 11, 10, 0, 0, 0, time.UTC)

	if err := NewNeighborhoodRepository(db).Create(ctx, testNeighborhood("neighborhood-1", "Centro", at)); err != nil {
		t.Fatalf("create neighborhood: %v", err)
	}
	institution := testInstitution("institution-1", "neighborhood-1", "Club", at)
	if err := NewInstitutionRepository(db).Create(ctx, institution); err != nil {
		t.Fatalf("create institution: %v", err)
	}
	teams := NewTeamRepository(db)
	if err := teams.Create(ctx, testTeam("team-1", "institution-1", "Sub 14", at)); err != nil {
		t.Fatalf("create team: %v", err)
	}

	got, err := teams.ByID(ctx, "team-1")
	if err != nil {
		t.Fatalf("ByID() error = %v", err)
	}
	if got.InstitutionID != "institution-1" || got.Name != "Sub 14" {
		t.Errorf("ByID() = %+v, want the stored associations", got)
	}

	if err := teams.Create(ctx, testTeam("team-2", "institution-1", "sub 14", at)); !errors.Is(err, apperr.ErrConflict) {
		t.Errorf("duplicate name error = %v, want apperr.ErrConflict", err)
	}
	if err := teams.Create(ctx, testTeam("team-3", "institution-1", "Sub 16", at)); err != nil {
		t.Errorf("another name error = %v, want nil", err)
	}
}

func TestTeamRepositoryListsOneInstitution(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 11, 10, 0, 0, 0, time.UTC)
	if err := NewNeighborhoodRepository(db).Create(ctx, testNeighborhood("neighborhood-1", "Centro", at)); err != nil {
		t.Fatalf("create neighborhood: %v", err)
	}
	institutions := NewInstitutionRepository(db)
	if err := institutions.Create(ctx, testInstitution("institution-1", "neighborhood-1", "Club", at)); err != nil {
		t.Fatalf("create institution: %v", err)
	}
	teams := NewTeamRepository(db)
	for _, team := range []domain.Team{
		testTeam("team-1", "institution-1", "Sub 14", at),
		testTeam("team-2", "institution-1", "Sub 16", at),
		testTeam("team-3", "institution-other", "Sub 18", at),
	} {
		if err := teams.Create(ctx, team); err != nil {
			t.Fatalf("create team %s: %v", team.ID, err)
		}
	}

	list, total, err := teams.ListByInstitution(ctx, "institution-1", query.Page{Number: 1, Size: 100}, nil, nil)
	if err != nil {
		t.Fatalf("ListByInstitution() error = %v", err)
	}
	if total != 2 || len(list) != 2 {
		t.Errorf("list = %d (total %d), want 2", len(list), total)
	}
	if _, _, err := teams.ListByInstitution(ctx, "missing", query.Page{Number: 1, Size: 10}, nil, nil); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("unknown institution error = %v, want apperr.ErrNotFound", err)
	}
}

func TestTeamRepositoryListsAcrossInstitutions(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 11, 10, 0, 0, 0, time.UTC)
	if err := NewNeighborhoodRepository(db).Create(ctx, testNeighborhood("neighborhood-1", "Centro", at)); err != nil {
		t.Fatalf("create neighborhood: %v", err)
	}
	institutions := NewInstitutionRepository(db)
	for _, institution := range []domain.Institution{
		testInstitution("institution-1", "neighborhood-1", "Club", at),
		testInstitution("institution-2", "neighborhood-1", "Escuela", at),
	} {
		if err := institutions.Create(ctx, institution); err != nil {
			t.Fatalf("create institution %s: %v", institution.ID, err)
		}
	}
	teams := NewTeamRepository(db)
	for _, team := range []domain.Team{
		testTeam("team-1", "institution-1", "Sub 14", at),
		testTeam("team-2", "institution-2", "Sub 16", at),
	} {
		if err := teams.Create(ctx, team); err != nil {
			t.Fatalf("create team %s: %v", team.ID, err)
		}
	}

	list, total, err := teams.ListSummaries(ctx, query.Page{Number: 1, Size: 100}, nil, nil)
	if err != nil {
		t.Fatalf("ListSummaries() error = %v", err)
	}
	if total != 2 || len(list) != 2 {
		t.Fatalf("list = %d (total %d), want 2", len(list), total)
	}
	byID := map[string]domain.TeamSummary{}
	for _, team := range list {
		byID[team.ID] = team
	}
	if got := byID["team-1"]; got.InstitutionName != "Club" || got.AthletesCount != 0 {
		t.Errorf("team-1 summary = %+v, want Club with an empty roster", got)
	}
	filtered, filteredTotal, err := teams.ListSummaries(ctx, query.Page{Number: 1, Size: 100}, nil, []query.Filter{{Field: "institution_id", Value: "institution-2"}})
	if err != nil {
		t.Fatalf("ListSummaries(institution) error = %v", err)
	}
	if filteredTotal != 1 || len(filtered) != 1 || filtered[0].ID != "team-2" {
		t.Errorf("institution filter = %+v (total %d), want team-2", filtered, filteredTotal)
	}
	none, noneTotal, err := teams.ListSummaries(ctx, query.Page{Number: 1, Size: 100}, nil, []query.Filter{{Field: "active", Value: "false"}})
	if err != nil {
		t.Fatalf("ListSummaries(active) error = %v", err)
	}
	if noneTotal != 0 || len(none) != 0 {
		t.Errorf("active=false list = %+v (total %d), want empty", none, noneTotal)
	}

	if _, err := db.ExecContext(ctx,
		`INSERT INTO athletes (id, first_name, last_name, document_number, foreigner, birth_date, created_at, updated_at) VALUES ('athlete-1', 'Ada', 'Lovelace', 'doc-1', 0, '2010-01-01', ?, ?)`,
		at, at); err != nil {
		t.Fatalf("create athlete: %v", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO team_athletes (team_id, athlete_id, created_at) VALUES ('team-1', 'athlete-1', ?)`,
		at); err != nil {
		t.Fatalf("add roster: %v", err)
	}
	withRoster, withRosterTotal, err := teams.ListSummaries(ctx, query.Page{Number: 1, Size: 100}, nil, []query.Filter{{Field: "has_roster", Value: "true"}})
	if err != nil {
		t.Fatalf("ListSummaries(has_roster) error = %v", err)
	}
	if withRosterTotal != 1 || len(withRoster) != 1 || withRoster[0].ID != "team-1" || withRoster[0].AthletesCount != 1 {
		t.Errorf("has_roster=true list = %+v (total %d), want team-1 with one athlete", withRoster, withRosterTotal)
	}
}

func TestInstitutionRepositoryUpdatesNeighborhood(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 11, 10, 0, 0, 0, time.UTC)
	neighborhoods := NewNeighborhoodRepository(db)
	for _, neighborhood := range []domain.Neighborhood{
		testNeighborhood("neighborhood-1", "Centro", at),
		testNeighborhood("neighborhood-2", "Sur", at),
	} {
		if err := neighborhoods.Create(ctx, neighborhood); err != nil {
			t.Fatalf("create neighborhood %s: %v", neighborhood.ID, err)
		}
	}
	institutions := NewInstitutionRepository(db)
	if err := institutions.Create(ctx, testInstitution("institution-1", "neighborhood-1", "Club", at)); err != nil {
		t.Fatalf("create institution: %v", err)
	}

	got, err := institutions.ByID(ctx, "institution-1")
	if err != nil {
		t.Fatalf("ByID() error = %v", err)
	}
	if got.NeighborhoodID != "neighborhood-1" {
		t.Errorf("NeighborhoodID = %q, want %q", got.NeighborhoodID, "neighborhood-1")
	}

	got, err = institutions.Update(ctx, "institution-1", "neighborhood-2", "Club", "", at.Add(time.Hour))
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if got.NeighborhoodID != "neighborhood-2" {
		t.Errorf("NeighborhoodID = %q, want %q", got.NeighborhoodID, "neighborhood-2")
	}
}

func TestRepositoriesRetainReferencedRecords(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 11, 10, 0, 0, 0, time.UTC)
	neighborhoods := NewNeighborhoodRepository(db)
	institutions := NewInstitutionRepository(db)
	if err := neighborhoods.Create(ctx, testNeighborhood("neighborhood-1", "Centro", at)); err != nil {
		t.Fatalf("create neighborhood: %v", err)
	}
	if err := institutions.Create(ctx, testInstitution("institution-1", "neighborhood-1", "Club", at)); err != nil {
		t.Fatalf("create institution: %v", err)
	}
	teams := NewTeamRepository(db)
	if err := teams.Create(ctx, testTeam("team-1", "institution-1", "Sub 14", at)); err != nil {
		t.Fatalf("create team: %v", err)
	}

	if got, err := institutions.Deactivate(ctx, "institution-1", at); err != nil || got.Active {
		t.Errorf("deactivate institution with active team = %+v, %v; want inactive", got, err)
	}
	if got, err := institutions.Reactivate(ctx, "institution-1", at); err != nil || !got.Active {
		t.Errorf("reactivate institution = %+v, %v; want active", got, err)
	}

	if _, err := teams.Deactivate(ctx, "team-1", at); err != nil {
		t.Fatalf("deactivate team: %v", err)
	}
	if got, err := institutions.Deactivate(ctx, "institution-1", at); err != nil || got.Active {
		t.Errorf("deactivate free institution = %+v, %v; want inactive", got, err)
	}
	if _, err := neighborhoods.ByID(ctx, "neighborhood-1"); err != nil {
		t.Errorf("neighborhood disappeared after institution changes: %v", err)
	}
}
