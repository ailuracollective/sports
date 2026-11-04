package domain

import (
	"errors"
	"strings"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func TestNormalizeEmail(t *testing.T) {
	for _, tt := range []struct {
		in, want string
	}{
		{"Ada@Example.COM", "ada@example.com"},
		{"  ada@example.com  ", "ada@example.com"},
		{"", ""},
	} {
		if got := NormalizeEmail(tt.in); got != tt.want {
			t.Errorf("NormalizeEmail(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestNormalizeName(t *testing.T) {
	if got, want := NormalizeName("  Ada Lovelace  "), "Ada Lovelace"; got != want {
		t.Errorf("NormalizeName() = %q, want %q", got, want)
	}
}

func TestValidateRegistration(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		display  string
		password string
		invalid  []string
	}{
		{
			name:  "valid",
			email: "ada@example.com", display: "Ada", password: "supersecret",
		},
		{
			name:  "password at byte limit",
			email: "ada@example.com", display: "Ada", password: strings.Repeat("a", MaxPasswordLength),
		},
		{
			name:  "missing email",
			email: "", display: "Ada", password: "supersecret",
			invalid: []string{"email"},
		},
		{
			name:  "malformed email",
			email: "not-an-email", display: "Ada", password: "supersecret",
			invalid: []string{"email"},
		},
		{
			name:  "email with display name",
			email: "Ada <ada@example.com>", display: "Ada", password: "supersecret",
			invalid: []string{"email"},
		},
		{
			name:  "missing name",
			email: "ada@example.com", display: "", password: "supersecret",
			invalid: []string{"name"},
		},
		{
			name:  "name too long",
			email: "ada@example.com", display: strings.Repeat("a", MaxNameLength+1), password: "supersecret",
			invalid: []string{"name"},
		},
		{
			name:  "missing password",
			email: "ada@example.com", display: "Ada", password: "",
			invalid: []string{"password"},
		},
		{
			name:  "password too short",
			email: "ada@example.com", display: "Ada", password: "short",
			invalid: []string{"password"},
		},
		{
			name:  "password over the bcrypt limit",
			email: "ada@example.com", display: "Ada", password: strings.Repeat("a", MaxPasswordLength+1),
			invalid: []string{"password"},
		},
		{
			name:  "every field invalid",
			email: "nope", display: "", password: "x",
			invalid: []string{"email", "name", "password"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateRegistration(tt.email, tt.display, tt.password)
			if len(tt.invalid) == 0 {
				if err != nil {
					t.Fatalf("ValidateRegistration() error = %v, want nil", err)
				}
				return
			}

			var invalid *apperr.ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("ValidateRegistration() error = %v, want a validation error", err)
			}
			fields := make([]string, len(invalid.Fields))
			for i, field := range invalid.Fields {
				fields[i] = field.Field
			}
			if strings.Join(fields, ",") != strings.Join(tt.invalid, ",") {
				t.Fatalf("invalid fields = %v, want %v", fields, tt.invalid)
			}
		})
	}
}
