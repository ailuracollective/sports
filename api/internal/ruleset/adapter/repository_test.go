package adapter

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/query"
	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
	"github.com/ailuracollective/sports/api/internal/ruleset/migrations"
)

// newTestDB opens an isolated in-memory database with the ruleset schema.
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
	return db
}

func testRuleset(id, modalityID, code string, at time.Time) domain.Ruleset {
	return domain.Ruleset{
		ID:          id,
		ModalityID:  modalityID,
		Code:        code,
		Name:        code,
		Description: "seeded by the test",
		CreatedAt:   at,
		UpdatedAt:   at,
	}
}

func testVersion(id, rulesetID, createdBy string, at time.Time, capabilities ...domain.CapabilityValue) domain.Version {
	return domain.Version{
		ID:           id,
		RulesetID:    rulesetID,
		State:        domain.StateDraft,
		Version:      1,
		CreatedBy:    createdBy,
		Capabilities: capabilities,
		CreatedAt:    at,
		UpdatedAt:    at,
	}
}

func sides(perSide int) domain.CapabilityValue {
	return domain.CapabilityValue{
		Code:       "participants.sides",
		Version:    1,
		Parameters: map[string]any{"per_side": perSide},
	}
}

func TestRulesetRepositoryRoundTrip(t *testing.T) {
	repo := NewRulesetRepository(newTestDB(t))
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)

	if err := repo.Create(ctx, testRuleset("ruleset-1", "modality-1", "fifa-2026", createdAt)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	got, err := repo.ByID(ctx, "ruleset-1")
	if err != nil {
		t.Fatalf("ByID() error = %v", err)
	}
	if got.Code != "fifa-2026" || got.ModalityID != "modality-1" || got.Name != "fifa-2026" {
		t.Errorf("ByID() = %+v, want the stored row", got)
	}
	if !got.CreatedAt.Equal(createdAt) || !got.UpdatedAt.Equal(createdAt) {
		t.Errorf("timestamps = %v, %v; want %v", got.CreatedAt, got.UpdatedAt, createdAt)
	}

	if _, err := repo.ByID(ctx, "missing"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("ByID(missing) error = %v, want apperr.ErrNotFound", err)
	}
}

func TestRulesetRepositoryListPagesAndSorts(t *testing.T) {
	repo := NewRulesetRepository(newTestDB(t))
	ctx := context.Background()
	at := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)

	for _, ruleset := range []domain.Ruleset{
		testRuleset("ruleset-1", "modality-1", "zeta", at),
		testRuleset("ruleset-2", "modality-1", "alpha", at),
	} {
		if err := repo.Create(ctx, ruleset); err != nil {
			t.Fatalf("Create(%q) error = %v", ruleset.Code, err)
		}
	}

	got, total, err := repo.List(ctx, query.Page{Number: 1, Size: 10}, []query.Sort{{Field: "code"}}, nil)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if total != 2 || len(got) != 2 {
		t.Fatalf("List() = %d rulesets of %d, want 2 of 2", len(got), total)
	}
	if got[0].Code != "alpha" || got[1].Code != "zeta" {
		t.Errorf("List() codes = %q, %q; want alpha then zeta", got[0].Code, got[1].Code)
	}

	page, total, err := repo.List(ctx, query.Page{Number: 2, Size: 1}, nil, nil)
	if err != nil {
		t.Fatalf("List(page 2) error = %v", err)
	}
	if total != 2 || len(page) != 1 || page[0].Code != "zeta" {
		t.Errorf("List(page 2) = %+v of %d, want zeta on page 2 of 2", page, total)
	}
}

func TestRulesetRepositoryScopesCodesToTheModality(t *testing.T) {
	repo := NewRulesetRepository(newTestDB(t))
	ctx := context.Background()
	createdAt := time.Now().UTC()

	if err := repo.Create(ctx, testRuleset("ruleset-1", "modality-1", "fifa-2026", createdAt)); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	err := repo.Create(ctx, testRuleset("ruleset-2", "modality-1", "fifa-2026", createdAt))
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("Create(duplicate code) error = %v, want apperr.ErrConflict", err)
	}

	// The same code under another modality is a distinct ruleset.
	if err := repo.Create(ctx, testRuleset("ruleset-3", "modality-2", "fifa-2026", createdAt)); err != nil {
		t.Fatalf("Create(same code, other modality) error = %v", err)
	}
}

func TestVersionRepositoryAssignsSequentialRevisions(t *testing.T) {
	db := newTestDB(t)
	rulesets := NewRulesetRepository(db)
	repo := NewVersionRepository(db)
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	if err := rulesets.Create(ctx, testRuleset("ruleset-1", "modality-1", "fifa-2026", createdAt)); err != nil {
		t.Fatalf("seed ruleset: %v", err)
	}
	if err := rulesets.Create(ctx, testRuleset("ruleset-2", "modality-1", "fiba-3x3", createdAt)); err != nil {
		t.Fatalf("seed ruleset: %v", err)
	}

	for i, want := range []int{1, 2, 3} {
		version, err := repo.Create(ctx, testVersion(uuid.NewString(), "ruleset-1", "admin", createdAt, sides(11)))
		if err != nil {
			t.Fatalf("Create(revision %d) error = %v", i+1, err)
		}
		if version.Revision != want {
			t.Fatalf("Create() revision = %d, want %d", version.Revision, want)
		}
		if version.State != domain.StateDraft || version.Version != 1 || version.CreatedBy != "admin" {
			t.Errorf("Create() = %+v, want draft version 1 by admin", version)
		}
		if len(version.Capabilities) != 1 || version.Capabilities[0].Parameters["per_side"] != float64(11) {
			t.Errorf("Create() capabilities = %+v, want per_side 11", version.Capabilities)
		}
	}

	// Revision numbering is per ruleset: another ruleset starts at 1.
	version, err := repo.Create(ctx, testVersion(uuid.NewString(), "ruleset-2", "admin", createdAt, sides(3)))
	if err != nil {
		t.Fatalf("Create(other ruleset) error = %v", err)
	}
	if version.Revision != 1 {
		t.Errorf("Create(other ruleset) revision = %d, want 1", version.Revision)
	}
}

func TestVersionRepositoryHistoryStaysAddressable(t *testing.T) {
	db := newTestDB(t)
	rulesets := NewRulesetRepository(db)
	repo := NewVersionRepository(db)
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	if err := rulesets.Create(ctx, testRuleset("ruleset-1", "modality-1", "fifa-2026", createdAt)); err != nil {
		t.Fatalf("seed ruleset: %v", err)
	}

	ids := make([]string, 0, 3)
	for range 3 {
		version, err := repo.Create(ctx, testVersion(uuid.NewString(), "ruleset-1", "admin", createdAt, sides(11)))
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		ids = append(ids, version.ID)
	}

	list, _, err := repo.List(ctx, "ruleset-1", query.Page{Number: 1, Size: 100}, nil)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("len(list) = %d, want 3", len(list))
	}
	for i, version := range list {
		if version.Revision != i+1 || version.ID != ids[i] {
			t.Fatalf("list[%d] = revision %d id %q, want revision %d id %q", i, version.Revision, version.ID, i+1, ids[i])
		}
	}

	// Every historical revision keeps resolving by number after later ones
	// exist: history is never rewritten when a new draft starts.
	for i, id := range ids {
		version, err := repo.ByRevision(ctx, "ruleset-1", i+1)
		if err != nil {
			t.Fatalf("ByRevision(%d) error = %v", i+1, err)
		}
		if version.ID != id {
			t.Errorf("ByRevision(%d) id = %q, want %q", i+1, version.ID, id)
		}
	}
	if _, err := repo.ByRevision(ctx, "ruleset-1", 99); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("ByRevision(99) error = %v, want apperr.ErrNotFound", err)
	}
}

func TestVersionRepositoryUpdateDraftBumpsAndReplaces(t *testing.T) {
	db := newTestDB(t)
	rulesets := NewRulesetRepository(db)
	repo := NewVersionRepository(db)
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	if err := rulesets.Create(ctx, testRuleset("ruleset-1", "modality-1", "fifa-2026", createdAt)); err != nil {
		t.Fatalf("seed ruleset: %v", err)
	}
	version, err := repo.Create(ctx, testVersion("version-1", "ruleset-1", "admin", createdAt, sides(11)))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	updated, err := repo.UpdateDraft(ctx, version.ID, 1, []domain.CapabilityValue{sides(7)}, updatedAt)
	if err != nil {
		t.Fatalf("UpdateDraft() error = %v", err)
	}
	if updated.Version != 2 {
		t.Errorf("Version = %d, want 2", updated.Version)
	}
	if !updated.UpdatedAt.Equal(updatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", updated.UpdatedAt, updatedAt)
	}
	if len(updated.Capabilities) != 1 || updated.Capabilities[0].Parameters["per_side"] != float64(7) {
		t.Errorf("capabilities = %+v, want the replaced per_side 7", updated.Capabilities)
	}
	// Identity and provenance survive an edit.
	if updated.Revision != 1 || updated.State != domain.StateDraft || updated.CreatedBy != "admin" ||
		!updated.CreatedAt.Equal(createdAt) {
		t.Errorf("updated = %+v, want revision 1 draft by admin at creation time", updated)
	}

	// A retry with the same expected version loses instead of replaying.
	if _, err := repo.UpdateDraft(ctx, version.ID, 1, []domain.CapabilityValue{sides(11)}, updatedAt); !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("UpdateDraft(stale counter) error = %v, want apperr.ErrConflict", err)
	}

	if _, err := repo.UpdateDraft(ctx, "missing", 1, []domain.CapabilityValue{sides(11)}, updatedAt); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("UpdateDraft(missing) error = %v, want apperr.ErrNotFound", err)
	}
}

func TestVersionRepositoryRejectsEditingPublishedRevision(t *testing.T) {
	db := newTestDB(t)
	rulesets := NewRulesetRepository(db)
	repo := NewVersionRepository(db)
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	if err := rulesets.Create(ctx, testRuleset("ruleset-1", "modality-1", "fifa-2026", createdAt)); err != nil {
		t.Fatalf("seed ruleset: %v", err)
	}
	version, err := repo.Create(ctx, testVersion("version-1", "ruleset-1", "admin", createdAt, sides(11)))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	// Publication belongs to a later slice, so seed the state directly: the
	// immutability guard is what this test pins.
	if _, err := db.NewUpdate().Model((*versionModel)(nil)).
		Set("state = ?", domain.StatePublished).Where("rv.id = ?", version.ID).Exec(ctx); err != nil {
		t.Fatalf("publish version: %v", err)
	}

	if _, err := repo.UpdateDraft(ctx, version.ID, 1, []domain.CapabilityValue{sides(7)}, createdAt.Add(time.Hour)); !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("UpdateDraft(published) error = %v, want apperr.ErrConflict", err)
	}
	stored, err := repo.ByID(ctx, version.ID)
	if err != nil {
		t.Fatalf("ByID() error = %v", err)
	}
	if len(stored.Capabilities) != 1 || stored.Capabilities[0].Parameters["per_side"] != float64(11) || stored.Version != 1 {
		t.Errorf("published revision = %+v, want the untouched snapshot", stored)
	}
}

func TestVersionRepositoryReadsOldSchemasWithoutRevalidating(t *testing.T) {
	db := newTestDB(t)
	rulesets := NewRulesetRepository(db)
	repo := NewVersionRepository(db)
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	if err := rulesets.Create(ctx, testRuleset("ruleset-1", "modality-1", "fifa-2026", createdAt)); err != nil {
		t.Fatalf("seed ruleset: %v", err)
	}
	// A capability version the registry no longer knows: a bump must never
	// reinterpret a stored snapshot, so reading must not consult the
	// registry at all.
	if _, err := db.NewInsert().Model(&versionModel{
		ID: "version-9", RulesetID: "ruleset-1", Revision: 9, State: domain.StatePublished,
		Version: 3, CreatedBy: "admin", CreatedAt: createdAt, UpdatedAt: createdAt,
	}).Exec(ctx); err != nil {
		t.Fatalf("seed published version: %v", err)
	}
	if _, err := db.NewInsert().Model(&capabilityModel{
		RulesetVersionID: "version-9", CapabilityCode: "participants.sides", Version: 9,
		Parameters: `{"per_side": 11, "retired_parameter": true}`,
	}).Exec(ctx); err != nil {
		t.Fatalf("seed published parameters: %v", err)
	}

	got, err := repo.ByID(ctx, "version-9")
	if err != nil {
		t.Fatalf("ByID(old schema) error = %v", err)
	}
	if len(got.Capabilities) != 1 || got.Capabilities[0].Version != 9 {
		t.Fatalf("ByID(old schema) = %+v, want the stored v9 snapshot", got)
	}
	params := got.Capabilities[0].Parameters
	if params["per_side"] != float64(11) || params["retired_parameter"] != true {
		t.Errorf("parameters = %+v, want the stored values verbatim", params)
	}
}

func TestVersionRepositoryConcurrentCreatesConflict(t *testing.T) {
	// Two connections on a WAL database, like the production DSN, so several
	// transactions really run at once. Losers must get apperr.ErrConflict,
	// never an internal busy error.
	db, err := sqlite.Open("file:"+filepath.Join(t.TempDir(), "rulesets.db")+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)", 2)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := sqlite.Migrate(ctx, db, migrations.Migrations()); err != nil {
		t.Fatalf("migrate database: %v", err)
	}

	rulesets := NewRulesetRepository(db)
	repo := NewVersionRepository(db)
	createdAt := time.Now().UTC()
	if err := rulesets.Create(ctx, testRuleset("ruleset-1", "modality-1", "fifa-2026", createdAt)); err != nil {
		t.Fatalf("seed ruleset: %v", err)
	}

	const n = 6
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := repo.Create(context.Background(), testVersion(uuid.NewString(), "ruleset-1", "admin", createdAt, sides(11)))
			errs[i] = err
		}(i)
	}
	wg.Wait()

	succeeded := 0
	for i, err := range errs {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, apperr.ErrConflict):
		default:
			t.Errorf("Create(goroutine %d) error = %v, want apperr.ErrConflict", i, err)
		}
	}
	if succeeded == 0 {
		t.Error("no concurrent create succeeded")
	}
}

func TestVersionRepositoryStoresEmptyParameters(t *testing.T) {
	db := newTestDB(t)
	rulesets := NewRulesetRepository(db)
	repo := NewVersionRepository(db)
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	if err := rulesets.Create(ctx, testRuleset("ruleset-1", "modality-1", "fifa-2026", createdAt)); err != nil {
		t.Fatalf("seed ruleset: %v", err)
	}

	version, err := repo.Create(ctx, testVersion("version-1", "ruleset-1", "admin", createdAt,
		domain.CapabilityValue{Code: "scoring.points", Version: 1}))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if len(version.Capabilities) != 1 || version.Capabilities[0].Parameters == nil || len(version.Capabilities[0].Parameters) != 0 {
		t.Errorf("capabilities = %+v, want an empty parameter map", version.Capabilities)
	}

	got, err := repo.ByID(ctx, "version-1")
	if err != nil {
		t.Fatalf("ByID() error = %v", err)
	}
	if got.Capabilities[0].Parameters == nil {
		t.Error("ByID() parameters = nil, want an empty map")
	}
}

// TestRulesetListFilters covers the case-insensitive contains filter and the
// match count behind the page.
func TestRulesetListFilters(t *testing.T) {
	repo := NewRulesetRepository(newTestDB(t))
	ctx := context.Background()
	at := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)

	for _, ruleset := range []domain.Ruleset{
		testRuleset("ruleset-1", "modality-1", "fifa-2026", at),
		testRuleset("ruleset-2", "modality-1", "nba-2026", at),
	} {
		if err := repo.Create(ctx, ruleset); err != nil {
			t.Fatalf("Create(%s) error = %v", ruleset.Code, err)
		}
	}

	list, total, err := repo.List(ctx, query.Page{Number: 1, Size: 10}, nil,
		[]query.Filter{{Field: "name", Value: "FIFA"}})
	if err != nil {
		t.Fatalf("List(filtered) error = %v", err)
	}
	if total != 1 || len(list) != 1 || list[0].Code != "fifa-2026" {
		t.Fatalf("List(filtered) = %+v of %d, want fifa-2026 only", list, total)
	}

	list, total, err = repo.List(ctx, query.Page{Number: 1, Size: 1}, nil,
		[]query.Filter{{Field: "code", Value: "2026"}})
	if err != nil {
		t.Fatalf("List(code filter) error = %v", err)
	}
	if total != 2 || len(list) != 1 {
		t.Fatalf("List(code filter) = %d rows of %d, want 1 of 2", len(list), total)
	}

	// Sorting by a LOWER(...) expression must reach SQL as an expression, not
	// as a quoted identifier.
	list, _, err = repo.List(ctx, query.Page{Number: 1, Size: 10},
		[]query.Sort{{Field: "name", Desc: true}}, nil)
	if err != nil {
		t.Fatalf("List(sort name) error = %v", err)
	}
	if len(list) < 2 || list[0].Code != "nba-2026" {
		t.Fatalf("List(sort name desc) first = %+v, want nba-2026", list[0])
	}
}
