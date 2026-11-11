package domain

import (
	"strings"
	"testing"
)

func TestValidateNeighborhood(t *testing.T) {
	if err := ValidateNeighborhood("Centro", "Near the river"); err != nil {
		t.Errorf("valid neighborhood error = %v", err)
	}
	if err := ValidateNeighborhood("", ""); err == nil {
		t.Error("missing name error = nil, want a validation error")
	}
	if err := ValidateNeighborhood(strings.Repeat("a", MaxNameLength+1), ""); err == nil {
		t.Error("long name error = nil, want a validation error")
	}
	if err := ValidateNeighborhood("Centro", strings.Repeat("a", MaxDescriptionLength+1)); err == nil {
		t.Error("long description error = nil, want a validation error")
	}
}

func TestValidateTeamDefinitionRequiresInstitution(t *testing.T) {
	if err := ValidateTeamDefinition("institution-1", "Sub 14", ""); err != nil {
		t.Errorf("valid team error = %v", err)
	}
	if err := ValidateTeamDefinition("", "Sub 14", ""); err == nil {
		t.Error("missing institution error = nil, want a validation error")
	}
}

func TestValidateInstitutionRequiresNeighborhood(t *testing.T) {
	if err := ValidateInstitution("neighborhood-1", "Club", ""); err != nil {
		t.Errorf("valid institution error = %v", err)
	}
	if err := ValidateInstitution("", "Club", ""); err == nil {
		t.Error("missing neighborhood error = nil, want a validation error")
	}
}
