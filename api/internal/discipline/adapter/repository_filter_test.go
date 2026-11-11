package adapter

import (
	"context"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// TestListsFilter covers the case-insensitive contains filter on both catalog
// lists and the match count behind the page.
func TestListsFilter(t *testing.T) {
	db := newTestDB(t)
	disciplines := NewDisciplineRepository(db)
	modalities := NewModalityRepository(db)
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)

	seedDiscipline(t, disciplines, "discipline-1", "football", createdAt)
	seedDiscipline(t, disciplines, "discipline-2", "futsal", createdAt)
	if err := modalities.Create(ctx, testModality("modality-1", "discipline-1", "football-11", createdAt)); err != nil {
		t.Fatalf("seed modality football-11: %v", err)
	}
	if err := modalities.Create(ctx, testModality("modality-2", "discipline-1", "football-7", createdAt)); err != nil {
		t.Fatalf("seed modality football-7: %v", err)
	}

	list, total, err := disciplines.List(ctx, query.Page{Number: 1, Size: 10}, nil,
		[]query.Filter{{Field: "code", Value: "FOOT"}})
	if err != nil {
		t.Fatalf("List(filtered) error = %v", err)
	}
	if total != 1 || len(list) != 1 || list[0].Code != "football" {
		t.Fatalf("List(filtered) = %+v of %d, want football only", list, total)
	}

	list, total, err = disciplines.List(ctx, query.Page{Number: 1, Size: 10}, nil,
		[]query.Filter{{Field: "name", Value: "fut"}})
	if err != nil {
		t.Fatalf("List(name filter) error = %v", err)
	}
	if total != 1 || len(list) != 1 || list[0].Code != "futsal" {
		t.Fatalf("List(name filter) = %+v of %d, want futsal only", list, total)
	}

	modalityList, modalityTotal, err := modalities.ListByDiscipline(ctx, "discipline-1", query.Page{Number: 1, Size: 1}, nil,
		[]query.Filter{{Field: "code", Value: "football-1"}})
	if err != nil {
		t.Fatalf("ListByDiscipline(filtered) error = %v", err)
	}
	if modalityTotal != 1 || len(modalityList) != 1 || modalityList[0].Code != "football-11" {
		t.Fatalf("ListByDiscipline(filtered) = %+v of %d, want football-11 only", modalityList, modalityTotal)
	}

	// Sorting by a LOWER(...) expression must reach SQL as an expression, not
	// as a quoted identifier.
	list, _, err = disciplines.List(ctx, query.Page{Number: 1, Size: 10},
		[]query.Sort{{Field: "name", Desc: true}}, nil)
	if err != nil {
		t.Fatalf("List(sort name) error = %v", err)
	}
	if len(list) < 2 || list[0].Code != "futsal" {
		t.Fatalf("List(sort name desc) first = %+v, want futsal", list[0])
	}

	modalityList, _, err = modalities.ListByDiscipline(ctx, "discipline-1", query.Page{Number: 1, Size: 10},
		[]query.Sort{{Field: "name", Desc: true}}, nil)
	if err != nil {
		t.Fatalf("ListByDiscipline(sort name) error = %v", err)
	}
	if len(modalityList) < 2 || modalityList[0].Code != "football-7" {
		t.Fatalf("ListByDiscipline(sort name desc) first = %+v, want football-7", modalityList[0])
	}
}
