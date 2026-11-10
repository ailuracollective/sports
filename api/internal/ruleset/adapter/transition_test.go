package adapter

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/query"
	"github.com/ailuracollective/sports/api/internal/ruleset/domain"
	"github.com/ailuracollective/sports/api/internal/ruleset/migrations"
)

func seedDraft(t *testing.T, repo *VersionRepository, rulesets *RulesetRepository, at time.Time) domain.Version {
	t.Helper()

	ctx := context.Background()
	if err := rulesets.Create(ctx, testRuleset("ruleset-1", "modality-1", "fifa-2026", at)); err != nil {
		t.Fatalf("seed ruleset: %v", err)
	}
	version, err := repo.Create(ctx, testVersion("version-1", "ruleset-1", "admin", at, sides(11)))
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	return version
}

func TestVersionRepositoryTransitionPublishes(t *testing.T) {
	db := newTestDB(t)
	rulesets := NewRulesetRepository(db)
	repo := NewVersionRepository(db)
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	seedDraft(t, repo, rulesets, createdAt)

	validatedAt := createdAt.Add(time.Hour)
	publishedAt := createdAt.Add(2 * time.Hour)

	validated, err := repo.Transition(ctx, "version-1", domain.StateDraft, domain.StateValidated, domain.EventValidate, "reviewer-1", 1, validatedAt)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if validated.State != domain.StateValidated || validated.Version != 2 {
		t.Errorf("validated = state %q version %d, want validated 2", validated.State, validated.Version)
	}
	if !validated.UpdatedAt.Equal(validatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", validated.UpdatedAt, validatedAt)
	}
	if validated.PublishedAt != nil || validated.PublishedBy != "" {
		t.Errorf("validated has publication metadata = %+v, want none", validated)
	}

	published, err := repo.Transition(ctx, "version-1", domain.StateValidated, domain.StatePublished, domain.EventPublish, "publisher-1", 2, publishedAt)
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if published.State != domain.StatePublished || published.Version != 3 {
		t.Errorf("published = state %q version %d, want published 3", published.State, published.Version)
	}
	if published.PublishedBy != "publisher-1" || published.PublishedAt == nil || !published.PublishedAt.Equal(publishedAt) {
		t.Errorf("PublishedBy/At = %q/%v, want publisher-1 at %v", published.PublishedBy, published.PublishedAt, publishedAt)
	}
	// Parameters are untouched by publication.
	if len(published.Capabilities) != 1 || published.Capabilities[0].Parameters["per_side"] != float64(11) {
		t.Errorf("capabilities = %+v, want the untouched snapshot", published.Capabilities)
	}

	var rows []transitionModel
	if err := db.NewSelect().Model(&rows).Where("rvt.ruleset_version_id = ?", "version-1").Order("rvt.id ASC").Scan(ctx); err != nil {
		t.Fatalf("load audit: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("audit rows = %d, want 2", len(rows))
	}
	if rows[0].FromState != domain.StateDraft || rows[0].ToState != domain.StateValidated ||
		rows[0].Event != domain.EventValidate || rows[0].Actor != "reviewer-1" || !rows[0].CreatedAt.Equal(validatedAt) {
		t.Errorf("audit[0] = %+v, want draft→validated by reviewer-1 at %v", rows[0], validatedAt)
	}
	if rows[1].FromState != domain.StateValidated || rows[1].ToState != domain.StatePublished ||
		rows[1].Event != domain.EventPublish || rows[1].Actor != "publisher-1" || !rows[1].CreatedAt.Equal(publishedAt) {
		t.Errorf("audit[1] = %+v, want validated→published by publisher-1 at %v", rows[1], publishedAt)
	}
}

func TestVersionRepositoryTransitionRejectsStaleCounter(t *testing.T) {
	db := newTestDB(t)
	rulesets := NewRulesetRepository(db)
	repo := NewVersionRepository(db)
	ctx := context.Background()
	at := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	seedDraft(t, repo, rulesets, at)

	if _, err := repo.Transition(ctx, "version-1", domain.StateDraft, domain.StateValidated, domain.EventValidate, "actor", 99, at); !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("Transition(stale counter) error = %v, want apperr.ErrConflict", err)
	}
	stored, err := repo.ByID(ctx, "version-1")
	if err != nil {
		t.Fatalf("ByID() error = %v", err)
	}
	if stored.State != domain.StateDraft || stored.Version != 1 {
		t.Errorf("stored = state %q version %d, want the untouched draft 1", stored.State, stored.Version)
	}
}

func TestVersionRepositoryTransitionRejectsWrongFromState(t *testing.T) {
	db := newTestDB(t)
	rulesets := NewRulesetRepository(db)
	repo := NewVersionRepository(db)
	ctx := context.Background()
	at := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	seedDraft(t, repo, rulesets, at)

	if _, err := repo.Transition(ctx, "version-1", domain.StateValidated, domain.StatePublished, domain.EventPublish, "actor", 1, at); !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("Transition(wrong from state) error = %v, want apperr.ErrConflict", err)
	}

	var rows []transitionModel
	if err := db.NewSelect().Model(&rows).Where("rvt.ruleset_version_id = ?", "version-1").Scan(ctx); err != nil {
		t.Fatalf("load audit: %v", err)
	}
	if len(rows) != 0 {
		t.Errorf("audit rows = %d, want none after a rejected transition", len(rows))
	}
}

func TestVersionRepositoryTransitionMissing(t *testing.T) {
	repo := NewVersionRepository(newTestDB(t))
	at := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)

	if _, err := repo.Transition(context.Background(), "missing", domain.StateDraft, domain.StateValidated, domain.EventValidate, "actor", 1, at); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Transition(missing) error = %v, want apperr.ErrNotFound", err)
	}
}

func TestVersionRepositoryTransitionsListsHistory(t *testing.T) {
	db := newTestDB(t)
	rulesets := NewRulesetRepository(db)
	repo := NewVersionRepository(db)
	ctx := context.Background()
	base := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)
	seedDraft(t, repo, rulesets, base)

	moves := []struct {
		from, to, event, actor string
		expectedVersion        int
		at                     time.Time
	}{
		{domain.StateDraft, domain.StateValidated, domain.EventValidate, "reviewer-1", 1, base.Add(time.Hour)},
		{domain.StateValidated, domain.StateDraft, domain.EventReturnToDraft, "editor-1", 2, base.Add(2 * time.Hour)},
		{domain.StateDraft, domain.StateValidated, domain.EventValidate, "reviewer-2", 3, base.Add(3 * time.Hour)},
		{domain.StateValidated, domain.StatePublished, domain.EventPublish, "publisher-1", 4, base.Add(4 * time.Hour)},
	}
	for _, move := range moves {
		if _, err := repo.Transition(ctx, "version-1", move.from, move.to, move.event, move.actor, move.expectedVersion, move.at); err != nil {
			t.Fatalf("%s %s → %s: %v", move.event, move.from, move.to, err)
		}
	}

	records, _, err := repo.Transitions(ctx, "version-1", query.Page{Number: 1, Size: 100}, nil)
	if err != nil {
		t.Fatalf("Transitions() error = %v", err)
	}
	if len(records) != len(moves) {
		t.Fatalf("len(records) = %d, want %d", len(records), len(moves))
	}
	for i, move := range moves {
		record := records[i]
		if record.VersionID != "version-1" || record.From != move.from || record.To != move.to ||
			record.Event != move.event || record.Actor != move.actor || !record.At.Equal(move.at) {
			t.Errorf("records[%d] = %+v, want %s → %s by %s at %v", i, record, move.from, move.to, move.actor, move.at)
		}
	}

	empty, _, err := repo.Transitions(ctx, "no-such-version", query.Page{Number: 1, Size: 100}, nil)
	if err != nil {
		t.Fatalf("Transitions(missing) error = %v", err)
	}
	if len(empty) != 0 {
		t.Errorf("Transitions(missing) = %v, want an empty list", empty)
	}
}

func TestVersionRepositoryConcurrentTransitionsConflict(t *testing.T) {
	db, err := sqlite.Open("file:"+filepath.Join(t.TempDir(), "transitions.db")+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)", 2)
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
	at := time.Now().UTC()
	seedDraft(t, repo, rulesets, at)

	const n = 6
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := repo.Transition(context.Background(), "version-1", domain.StateDraft, domain.StateValidated, domain.EventValidate, "actor", 1, at)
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
			t.Errorf("Transition(goroutine %d) error = %v, want apperr.ErrConflict", i, err)
		}
	}
	if succeeded != 1 {
		t.Errorf("succeeded = %d, want exactly 1", succeeded)
	}
	stored, err := repo.ByID(ctx, "version-1")
	if err != nil {
		t.Fatalf("ByID() error = %v", err)
	}
	if stored.State != domain.StateValidated || stored.Version != 2 {
		t.Errorf("stored = state %q version %d, want validated 2", stored.State, stored.Version)
	}
}
