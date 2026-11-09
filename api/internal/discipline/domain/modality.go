package domain

import (
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// Modality is a rule-shape variant of one discipline: football-11 and
// football-7 share football without assuming sides, periods or scoring. Code is
// immutable and unique within its discipline; the display name and the
// description are not. Age and gender are not modalities, so nothing here
// classifies a participant.
type Modality struct {
	ID           string
	DisciplineID string
	Code         string
	Name         string
	Description  string
	Source       Source
	Active       bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// ValidateModalityDefinition returns every invalid field of a modality
// definition as a 422 validation error. It expects already normalized values.
func ValidateModalityDefinition(disciplineID, code, name, description string) error {
	fields := definitionFieldErrors(code, name, description)
	if disciplineID == "" {
		fields = append([]apperr.FieldError{{Field: "discipline", Detail: "is required"}}, fields...)
	}
	return apperr.Validation(fields...)
}
