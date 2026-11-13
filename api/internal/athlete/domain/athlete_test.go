package domain

import (
	"errors"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func TestAgeAtUsesTheReferenceDate(t *testing.T) {
	for _, tc := range []struct {
		name      string
		birthDate string
		reference string
		want      int
	}{
		{name: "day before birthday", birthDate: "2010-08-15", reference: "2026-08-14", want: 15},
		{name: "birthday", birthDate: "2010-08-15", reference: "2026-08-15", want: 16},
		{name: "day after birthday", birthDate: "2010-08-15", reference: "2026-08-16", want: 16},
		{name: "season reference in another year", birthDate: "2010-12-31", reference: "2027-01-01", want: 16},
		{name: "same date", birthDate: "2010-08-15", reference: "2010-08-15", want: 0},
	} {
		got, err := AgeAt(tc.birthDate, tc.reference)
		if err != nil {
			t.Errorf("%s: AgeAt() error = %v", tc.name, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%s: AgeAt() = %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestAgeAtRejectsInvalidDates(t *testing.T) {
	if _, err := AgeAt("15/08/2010", "2026-08-15"); err == nil {
		t.Error("AgeAt() with an invalid birth date = nil, want a validation error")
	}
	if _, err := AgeAt("2010-08-15", "2026-13-01"); err == nil {
		t.Error("AgeAt() with an invalid reference date = nil, want a validation error")
	}
	if _, err := AgeAt("2010-08-15", "2009-08-15"); err == nil {
		t.Error("AgeAt() before the birth date = nil, want a validation error")
	}
}

func TestValidateAthlete(t *testing.T) {
	if err := ValidateAthlete("Ada", "Lovelace", "0102030405", "2010-08-15"); err != nil {
		t.Fatalf("ValidateAthlete(valid) error = %v", err)
	}

	var invalid *apperr.ValidationError
	err := ValidateAthlete("", "", "", "not-a-date")
	if !errors.As(err, &invalid) {
		t.Fatalf("ValidateAthlete(invalid) error = %v, want *apperr.ValidationError", err)
	}
	if len(invalid.Fields) != 4 {
		t.Errorf("fields = %+v, want first_name, last_name, document_number and birth_date", invalid.Fields)
	}
}

func TestAffiliationPeriodValidation(t *testing.T) {
	if err := ValidateAffiliationAssignment("institution-1", "2026-01-01"); err != nil {
		t.Fatalf("ValidateAffiliationAssignment(valid) error = %v", err)
	}
	if err := ValidateAffiliationAssignment("", "2026-01-01"); err == nil {
		t.Error("ValidateAffiliationAssignment(no institution) = nil, want an error")
	}
	if err := ValidateAffiliationEnd("2026-01-01", "2026-01-01"); err != nil {
		t.Errorf("ValidateAffiliationEnd(one day) error = %v", err)
	}
	if err := ValidateAffiliationEnd("2026-01-01", "2025-12-31"); err == nil {
		t.Error("ValidateAffiliationEnd(before start) = nil, want an error")
	}
}
