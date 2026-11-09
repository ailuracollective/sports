package domain

import (
	"errors"
	"strings"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func TestValidateRulesetDefinition(t *testing.T) {
	if err := ValidateDefinition("modality-1", "fifa-2026", "FIFA 2026", ""); err != nil {
		t.Fatalf("ValidateDefinition(valid) error = %v", err)
	}

	var invalid *apperr.ValidationError
	for _, tc := range []struct {
		name       string
		modalityID string
		code       string
		desc       string
	}{
		{name: "missing modality", modalityID: "", code: "fifa-2026"},
		{name: "invalid code", modalityID: "modality-1", code: "FIFA 2026"},
		{name: "long description", modalityID: "modality-1", code: "fifa-2026", desc: strings.Repeat("d", 256)},
	} {
		err := ValidateDefinition(tc.modalityID, tc.code, "FIFA 2026", tc.desc)
		if !errors.As(err, &invalid) {
			t.Errorf("%s: ValidateDefinition() error = %v, want *apperr.ValidationError", tc.name, err)
		}
	}
}

func TestValidateCapabilitiesRejectsDuplicates(t *testing.T) {
	err := ValidateCapabilities([]CapabilityValue{
		{Code: "participants.sides", Version: 1},
		{Code: "participants.sides", Version: 1},
	})
	var invalid *apperr.ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("ValidateCapabilities(duplicate) error = %v, want *apperr.ValidationError", err)
	}

	if err := ValidateCapabilities(nil); err != nil {
		t.Fatalf("ValidateCapabilities(empty) error = %v", err)
	}
}

func TestVersionEditableOnlyInDraft(t *testing.T) {
	for _, tc := range []struct {
		state string
		want  bool
	}{
		{StateDraft, true},
		{StateValidated, false},
		{StatePublished, false},
		{StateSuperseded, false},
	} {
		if got := (Version{State: tc.state}).Editable(); got != tc.want {
			t.Errorf("Version{State: %q}.Editable() = %v, want %v", tc.state, got, tc.want)
		}
	}
}
