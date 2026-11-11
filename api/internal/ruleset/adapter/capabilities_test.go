package adapter

import (
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/platform/query"
)

// TestFilterDefinitions covers the in-memory match of the capability catalog:
// case-insensitive contains per field, all filters applied together.
func TestFilterDefinitions(t *testing.T) {
	definitions := []capability.Definition{
		{Code: "match.clock", Name: "Match clock"},
		{Code: "match.score", Name: "Match score"},
		{Code: "team.size", Name: "Team size"},
	}

	if got := filterDefinitions(definitions, nil); len(got) != len(definitions) {
		t.Fatalf("no filters returned %d definitions, want %d", len(got), len(definitions))
	}

	got := filterDefinitions(definitions, []query.Filter{{Field: "code", Value: "MATCH"}})
	if len(got) != 2 {
		t.Fatalf("code filter returned %d definitions, want 2", len(got))
	}

	got = filterDefinitions(definitions, []query.Filter{
		{Field: "code", Value: "match"},
		{Field: "name", Value: "score"},
	})
	if len(got) != 1 || got[0].Code != "match.score" {
		t.Fatalf("combined filters = %+v, want match.score only", got)
	}
}
