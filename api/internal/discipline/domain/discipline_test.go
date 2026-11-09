package domain

import (
	"errors"
	"strings"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func TestNormalizeCode(t *testing.T) {
	for _, tt := range []struct {
		in, want string
	}{
		{"football", "football"},
		{"  Football  ", "football"},
		{"beach-volley_2x2", "beach-volley_2x2"},
		{"", ""},
	} {
		if got := NormalizeCode(tt.in); got != tt.want {
			t.Errorf("NormalizeCode(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestNormalizeText(t *testing.T) {
	if got, want := NormalizeText("  Beach Volleyball  "), "Beach Volleyball"; got != want {
		t.Errorf("NormalizeText() = %q, want %q", got, want)
	}
}

func TestValidateDefinition(t *testing.T) {
	tests := []struct {
		name        string
		code        string
		display     string
		description string
		invalid     []string
	}{
		{
			name:    "valid",
			code:    "football",
			display: "Football",
		},
		{
			name:    "valid with separators",
			code:    "beach-volley_2x2",
			display: "Beach volley 2x2",
		},
		{
			name:    "empty code",
			code:    "",
			display: "Football",
			invalid: []string{"code"},
		},
		{
			name:    "one character code",
			code:    "f",
			display: "Football",
			invalid: []string{"code"},
		},
		{
			name:    "uppercase code",
			code:    "Football",
			display: "Football",
			invalid: []string{"code"},
		},
		{
			name:    "code starts with a digit",
			code:    "1football",
			display: "Football",
			invalid: []string{"code"},
		},
		{
			name:    "code with a space",
			code:    "foot ball",
			display: "Football",
			invalid: []string{"code"},
		},
		{
			name:    "code with a dot",
			code:    "foot.ball",
			display: "Football",
			invalid: []string{"code"},
		},
		{
			name:    "code too long",
			code:    strings.Repeat("f", 65),
			display: "Football",
			invalid: []string{"code"},
		},
		{
			name:    "missing name",
			code:    "football",
			display: "",
			invalid: []string{"name"},
		},
		{
			name:    "name too long",
			code:    "football",
			display: strings.Repeat("n", 121),
			invalid: []string{"name"},
		},
		{
			name:        "description too long",
			code:        "football",
			display:     "Football",
			description: strings.Repeat("d", 256),
			invalid:     []string{"description"},
		},
		{
			name:    "every field invalid",
			code:    "Football!",
			display: "",
			invalid: []string{"code", "name"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateDefinition(tt.code, tt.display, tt.description)
			if len(tt.invalid) == 0 {
				if err != nil {
					t.Fatalf("ValidateDefinition() error = %v, want nil", err)
				}
				return
			}
			if got := invalidFields(t, err); !equalFields(got, tt.invalid) {
				t.Errorf("invalid fields = %v, want %v", got, tt.invalid)
			}
		})
	}
}

func invalidFields(t *testing.T, err error) []string {
	t.Helper()
	var validation *apperr.ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("error = %v, want *apperr.ValidationError", err)
	}
	fields := make([]string, 0, len(validation.Fields))
	for _, field := range validation.Fields {
		fields = append(fields, field.Field)
	}
	return fields
}

func equalFields(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
