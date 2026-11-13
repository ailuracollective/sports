package domain

import "testing"

func TestValidateSeasonJuvenileAge(t *testing.T) {
	maxAge := 20
	if err := ValidateSeason("2026", "2026-01-01", &maxAge); err != nil {
		t.Fatalf("ValidateSeason(valid) error = %v", err)
	}
	tooHigh := 101
	if err := ValidateSeason("2026", "2026-01-01", &tooHigh); err == nil {
		t.Error("ValidateSeason(juvenile_max_age 101) = nil, want an error")
	}
	tooLow := 0
	if err := ValidateSeason("2026", "2026-01-01", &tooLow); err == nil {
		t.Error("ValidateSeason(juvenile_max_age 0) = nil, want an error")
	}
	if err := ValidateSeason("2026", "2026-01-01", nil); err != nil {
		t.Errorf("ValidateSeason(nil juvenile age) error = %v, want nil", err)
	}
}
