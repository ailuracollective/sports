// Package domain defines athlete identities and their institutional
// affiliation periods.
package domain

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// DateLayout is the storage and wire format of a calendar date. Dates are kept
// as text so a period comparison never depends on a time zone.
const DateLayout = "2006-01-02"

// MaxNameLength is the longest athlete display name, in characters.
const MaxNameLength = 120

// MaxDocumentNumberLength is the longest identity document number, in
// characters. It covers a cédula and a foreign passport or document.
const MaxDocumentNumberLength = 30

// Athlete is a person who competes across seasons. The id is the stable
// identity; the names, document and birth date are mutable.
type Athlete struct {
	ID             string
	FirstName      string
	LastName       string
	DocumentNumber string
	Foreigner      bool
	BirthDate      string
	PhotoUpdatedAt *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// FullName is the display name built from the two stored name parts.
func (a Athlete) FullName() string {
	return NormalizeText(a.FirstName + " " + a.LastName)
}

// AthleteSummary is an athlete read together with the names of the current
// institution and team. It is a read model: writes still use Athlete.
type AthleteSummary struct {
	Athlete
	InstitutionID   string
	InstitutionName string
	TeamID          string
	TeamName        string
}

// Affiliation is one institutional period of an athlete. The periods of one
// athlete never overlap and at most one is open (EndDate nil). Closed periods
// are history and are never rewritten.
//
// shortcut: every stored affiliation is the primary one; a non-primary
// affiliation would need a primary flag and an open-period index scoped to it.
type Affiliation struct {
	ID            string
	AthleteID     string
	InstitutionID string
	StartDate     string
	EndDate       *string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// NormalizeText trims surrounding space from a display name.
func NormalizeText(value string) string {
	return strings.TrimSpace(value)
}

// ParseDate validates and returns a canonical calendar date.
func ParseDate(value string) (string, error) {
	value = NormalizeText(value)
	if _, err := time.Parse(DateLayout, value); err != nil {
		return "", apperr.Validation(apperr.FieldError{Field: "date", Detail: "must be a date in YYYY-MM-DD format"})
	}
	return value, nil
}

// PreviousDay returns the calendar day before date.
func PreviousDay(date string) (string, error) {
	parsed, err := time.Parse(DateLayout, date)
	if err != nil {
		return "", err
	}
	return parsed.AddDate(0, 0, -1).Format(DateLayout), nil
}

// AgeAt returns the age of an athlete on a reference date. A season passes its
// own reference date; the calculation never assumes today.
func AgeAt(birthDate, referenceDate string) (int, error) {
	birth, err := time.Parse(DateLayout, birthDate)
	if err != nil {
		return 0, apperr.Validation(apperr.FieldError{Field: "birth_date", Detail: "must be a date in YYYY-MM-DD format"})
	}
	reference, err := time.Parse(DateLayout, referenceDate)
	if err != nil {
		return 0, apperr.Validation(apperr.FieldError{Field: "reference_date", Detail: "must be a date in YYYY-MM-DD format"})
	}
	if reference.Before(birth) {
		return 0, apperr.Validation(apperr.FieldError{Field: "reference_date", Detail: "must not be before the birth date"})
	}
	age := reference.Year() - birth.Year()
	if reference.Month() < birth.Month() ||
		(reference.Month() == birth.Month() && reference.Day() < birth.Day()) {
		age--
	}
	return age, nil
}

// ValidateAthlete returns every invalid field of an athlete as a 422
// validation error. Values are expected to be normalized.
func ValidateAthlete(firstName, lastName, documentNumber, birthDate string) error {
	var fields []apperr.FieldError
	for _, part := range []struct {
		field string
		value string
	}{
		{"first_name", firstName},
		{"last_name", lastName},
	} {
		switch {
		case part.value == "":
			fields = append(fields, apperr.FieldError{Field: part.field, Detail: "is required"})
		case utf8.RuneCountInString(part.value) > MaxNameLength:
			fields = append(fields, apperr.FieldError{Field: part.field, Detail: "must be at most 120 characters"})
		}
	}
	switch {
	case documentNumber == "":
		fields = append(fields, apperr.FieldError{Field: "document_number", Detail: "is required"})
	case utf8.RuneCountInString(documentNumber) > MaxDocumentNumberLength:
		fields = append(fields, apperr.FieldError{Field: "document_number", Detail: "must be at most 30 characters"})
	}
	if _, err := ParseDate(birthDate); err != nil {
		fields = append(fields, apperr.FieldError{Field: "birth_date", Detail: "must be a date in YYYY-MM-DD format"})
	}
	return apperr.Validation(fields...)
}

// ValidateAffiliationAssignment returns every invalid field of a new
// affiliation period. The institution is required.
func ValidateAffiliationAssignment(institutionID, startDate string) error {
	var fields []apperr.FieldError
	if institutionID == "" {
		fields = append(fields, apperr.FieldError{Field: "institution", Detail: "is required"})
	}
	if _, err := ParseDate(startDate); err != nil {
		fields = append(fields, apperr.FieldError{Field: "start_date", Detail: "must be a date in YYYY-MM-DD format"})
	}
	return apperr.Validation(fields...)
}

// ValidateAffiliationEnd checks that endDate closes an open period without
// starting before it.
func ValidateAffiliationEnd(startDate, endDate string) error {
	if _, err := ParseDate(endDate); err != nil {
		return apperr.Validation(apperr.FieldError{Field: "end_date", Detail: "must be a date in YYYY-MM-DD format"})
	}
	if endDate < startDate {
		return apperr.Validation(apperr.FieldError{Field: "end_date", Detail: "must not be before the start date"})
	}
	return nil
}
