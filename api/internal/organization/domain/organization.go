// Package domain defines the neighborhood, institution and team identities and
// their rules.
package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

const (
	// MaxNameLength is the longest display name, in characters.
	MaxNameLength = 120
	// MaxDescriptionLength is the longest description, in characters.
	MaxDescriptionLength = 255
)

// Neighborhood is an administrative area institutions belong to. Its id is
// the stable identity; the display name and the description are mutable.
// Neighborhoods always exist: they have no active or retired state.
type Neighborhood struct {
	ID          string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Institution is an organization that owns teams and may belong to one
// neighborhood. Its id is the stable identity; the display name, the
// description and the neighborhood are mutable.
type Institution struct {
	ID             string
	NeighborhoodID string
	Name           string
	Description    string
	Active         bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Team is a team owned by exactly one institution. Its location comes from the
// institution's neighborhood, never from a direct team association.
type Team struct {
	ID             string
	InstitutionID  string
	Name           string
	Description    string
	Active         bool
	CrestUpdatedAt *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// TeamSummary is a team read together with its owning institution's name and
// the size of its current roster. It is a read model: writes still use Team.
type TeamSummary struct {
	Team
	InstitutionName string
	AthletesCount   int
}

// NormalizeText trims surrounding space from a display name or description.
func NormalizeText(value string) string {
	return strings.TrimSpace(value)
}

// ValidateNeighborhood returns every invalid field of a neighborhood as a 422
// validation error. It expects already normalized values.
func ValidateNeighborhood(name, description string) error {
	return apperr.Validation(nameDescriptionErrors(name, description)...)
}

// ValidateInstitution returns every invalid field of an institution as a 422
// validation error. The neighborhood is required. It expects already
// normalized values.
func ValidateInstitution(neighborhoodID, name, description string) error {
	fields := nameDescriptionErrors(name, description)
	if neighborhoodID == "" {
		fields = append([]apperr.FieldError{{Field: "neighborhood", Detail: "is required"}}, fields...)
	}
	return apperr.Validation(fields...)
}

// ValidateTeamDefinition returns every invalid field of a team as a 422
// validation error. The institution is required.
func ValidateTeamDefinition(institutionID, name, description string) error {
	fields := nameDescriptionErrors(name, description)
	if institutionID == "" {
		fields = append([]apperr.FieldError{{Field: "institution", Detail: "is required"}}, fields...)
	}
	return apperr.Validation(fields...)
}

// nameDescriptionErrors is the name and description check shared by the three
// identities.
func nameDescriptionErrors(name, description string) []apperr.FieldError {
	var fields []apperr.FieldError
	switch {
	case name == "":
		fields = append(fields, apperr.FieldError{Field: "name", Detail: "is required"})
	case utf8.RuneCountInString(name) > MaxNameLength:
		fields = append(fields, apperr.FieldError{Field: "name", Detail: "must be at most 120 characters"})
	}
	if utf8.RuneCountInString(description) > MaxDescriptionLength {
		fields = append(fields, apperr.FieldError{Field: "description", Detail: "must be at most 255 characters"})
	}
	return fields
}
