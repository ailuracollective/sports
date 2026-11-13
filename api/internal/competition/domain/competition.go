// Package domain defines seasons, championships and competitions.
package domain

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// DateLayout is the storage and wire format of a calendar date.
const DateLayout = "2006-01-02"

// MaxNameLength is the longest display name, in characters.
const MaxNameLength = 120

// Season is a named period with an age reference date used to classify
// athletes. The reference date is immutable-ish metadata: age classification
// always uses it instead of today.
type Season struct {
	ID               string
	Name             string
	AgeReferenceDate string
	StartDate        string
	EndDate          string
	// JuvenileMaxAge is the inclusive maximum age that makes an athlete
	// juvenile in this season. Nil means the rule is not configured.
	JuvenileMaxAge *int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Championship groups competitions inside one season. Competitions inside the
// same championship do not share sporting state.
type Championship struct {
	ID       string
	SeasonID string
	Name     string
	// CompetitionsCount is a read-model count filled by list queries.
	CompetitionsCount int
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// Competition is one sporting contest pinned to a modality and an immutable
// ruleset revision. Pinning the revision id means a later ruleset change
// never reinterprets historical results.
type Competition struct {
	ID               string
	ChampionshipID   string
	ModalityID       string
	RulesetVersionID string
	Name             string
	Policy           string
	// Read-model labels filled by list and read queries.
	ModalityName    string
	RulesetCode     string
	RulesetRevision int
	RulesetState    string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// NormalizeText trims surrounding space.
func NormalizeText(value string) string {
	return strings.TrimSpace(value)
}

// ValidateSeasonDates checks optional start/end dates of a season.
func ValidateSeasonDates(startDate, endDate string) error {
	var fields []apperr.FieldError
	if startDate != "" {
		if _, err := time.Parse(DateLayout, startDate); err != nil {
			fields = append(fields, apperr.FieldError{Field: "start_date", Detail: "must be a date in YYYY-MM-DD format"})
		}
	}
	if endDate != "" {
		if _, err := time.Parse(DateLayout, endDate); err != nil {
			fields = append(fields, apperr.FieldError{Field: "end_date", Detail: "must be a date in YYYY-MM-DD format"})
		}
	}
	if startDate != "" && endDate != "" && endDate < startDate {
		fields = append(fields, apperr.FieldError{Field: "end_date", Detail: "must not be before the start date"})
	}
	return apperr.Validation(fields...)
}

// ValidateSeason returns every invalid field of a season.
func ValidateSeason(name, ageReferenceDate string, juvenileMaxAge *int) error {
	var fields []apperr.FieldError
	switch {
	case name == "":
		fields = append(fields, apperr.FieldError{Field: "name", Detail: "is required"})
	case len([]rune(name)) > MaxNameLength:
		fields = append(fields, apperr.FieldError{Field: "name", Detail: "must be at most 120 characters"})
	}
	if _, err := time.Parse(DateLayout, ageReferenceDate); err != nil {
		fields = append(fields, apperr.FieldError{Field: "age_reference_date", Detail: "must be a date in YYYY-MM-DD format"})
	}
	if juvenileMaxAge != nil && (*juvenileMaxAge < 1 || *juvenileMaxAge > 100) {
		fields = append(fields, apperr.FieldError{Field: "juvenile_max_age", Detail: "must be between 1 and 100"})
	}
	return apperr.Validation(fields...)
}

// ValidateChampionship returns every invalid field of a championship.
func ValidateChampionship(name string) error {
	var fields []apperr.FieldError
	switch {
	case name == "":
		fields = append(fields, apperr.FieldError{Field: "name", Detail: "is required"})
	case len([]rune(name)) > MaxNameLength:
		fields = append(fields, apperr.FieldError{Field: "name", Detail: "must be at most 120 characters"})
	}
	return apperr.Validation(fields...)
}

// ValidateCompetitionPolicy checks that policy is a JSON object (or empty,
// normalized to "{}").
func ValidateCompetitionPolicy(policy string) (string, error) {
	policy = strings.TrimSpace(policy)
	if policy == "" {
		return "{}", nil
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(policy), &obj); err != nil {
		return "", apperr.Validation(apperr.FieldError{Field: "policy", Detail: "must be a JSON object"})
	}
	return policy, nil
}

// ValidateCompetition returns every invalid field of a competition.
func ValidateCompetition(name, policy string) error {
	var fields []apperr.FieldError
	switch {
	case name == "":
		fields = append(fields, apperr.FieldError{Field: "name", Detail: "is required"})
	case len([]rune(name)) > MaxNameLength:
		fields = append(fields, apperr.FieldError{Field: "name", Detail: "must be at most 120 characters"})
	}
	if _, err := ValidateCompetitionPolicy(policy); err != nil {
		fields = append(fields, apperr.FieldError{Field: "policy", Detail: "must be a JSON object"})
	}
	return apperr.Validation(fields...)
}
