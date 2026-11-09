package adapter

import (
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/discipline/domain"
	"github.com/ailuracollective/sports/api/internal/platform/capability"
	"github.com/ailuracollective/sports/api/internal/platform/capability/builtin"
	"github.com/ailuracollective/sports/api/internal/platform/statemachine"
	ruledomain "github.com/ailuracollective/sports/api/internal/ruleset/domain"
)

// adapterRulesetDefinition returns the frozen lifecycle definition used by
// the state machine in tests.
func adapterRulesetDefinition() statemachine.Definition {
	return ruledomain.Definition()
}

// seededDisciplineID and seededModalityID are fixed so the seeded modality
// points at the seeded discipline across helper calls.
const (
	seededDisciplineID = "0195c0de-0000-7000-8000-0000000000d1"
	seededModalityID   = "0195c0de-0000-7000-8000-0000000000d2"
)

// disciplineDomain is the seeded catalog row shared by the router tests.
func disciplineDomain() domain.Discipline {
	return domain.Discipline{
		ID:        seededDisciplineID,
		Code:      "football",
		Name:      "Football",
		Source:    domain.SourceCustom,
		Active:    true,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
}

// modalityDomain is the seeded modality row shared by the router tests.
func modalityDomain() domain.Modality {
	return domain.Modality{
		ID:           seededModalityID,
		DisciplineID: seededDisciplineID,
		Code:         "football-11",
		Name:         "11-a-side",
		Source:       domain.SourceCustom,
		Active:       true,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
}

// newTestCatalog builds the frozen builtin capability registry.
func newTestCatalog(t *testing.T) capability.Catalog {
	t.Helper()
	registry := capability.NewRegistry()
	if err := registry.Register(builtin.Definitions()...); err != nil {
		t.Fatalf("register capabilities: %v", err)
	}
	if err := registry.Freeze(); err != nil {
		t.Fatalf("freeze capabilities: %v", err)
	}
	return registry
}
