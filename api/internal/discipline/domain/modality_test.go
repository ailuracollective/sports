package domain

import (
	"strings"
	"testing"
)

func TestValidateModalityDefinition(t *testing.T) {
	tests := []struct {
		name         string
		disciplineID string
		code         string
		display      string
		description  string
		invalid      []string
	}{
		{
			name:         "valid",
			disciplineID: "discipline-1",
			code:         "football-7",
			display:      "Football 7",
		},
		{
			name:         "valid with separators",
			disciplineID: "discipline-1",
			code:         "basketball_3x3",
			display:      "Basketball 3x3",
		},
		{
			name:    "missing parent",
			code:    "football-7",
			display: "Football 7",
			invalid: []string{"discipline"},
		},
		{
			name:         "invalid code",
			disciplineID: "discipline-1",
			code:         "Football 7",
			display:      "Football 7",
			invalid:      []string{"code"},
		},
		{
			name:         "missing name",
			disciplineID: "discipline-1",
			code:         "football-7",
			invalid:      []string{"name"},
		},
		{
			name:         "name too long",
			disciplineID: "discipline-1",
			code:         "football-7",
			display:      strings.Repeat("n", 121),
			invalid:      []string{"name"},
		},
		{
			name:         "description too long",
			disciplineID: "discipline-1",
			code:         "football-7",
			display:      "Football 7",
			description:  strings.Repeat("d", 256),
			invalid:      []string{"description"},
		},
		{
			name:    "every field invalid",
			code:    "Football 7!",
			invalid: []string{"discipline", "code", "name"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateModalityDefinition(tt.disciplineID, tt.code, tt.display, tt.description)
			if len(tt.invalid) == 0 {
				if err != nil {
					t.Fatalf("ValidateModalityDefinition() error = %v, want nil", err)
				}
				return
			}
			if got := invalidFields(t, err); !equalFields(got, tt.invalid) {
				t.Errorf("invalid fields = %v, want %v", got, tt.invalid)
			}
		})
	}
}
