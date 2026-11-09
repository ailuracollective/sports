// Package domain defines the sports discipline catalog and its rules.
package domain

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// Source distinguishes code-owned definitions from administrator data.
type Source string

const (
	// SourceBuiltin marks a definition seeded by the application. It cannot be
	// deleted or re-coded, only deactivated.
	SourceBuiltin Source = "builtin"
	// SourceCustom marks a definition an administrator created.
	SourceCustom Source = "custom"
)

const (
	// MaxNameLength is the longest display name, in characters.
	MaxNameLength = 120
	// MaxDescriptionLength is the longest description, in characters.
	MaxDescriptionLength = 255
)

// codePattern accepts a stable code: 2 to 64 characters, starting with a
// lowercase letter, then lowercase letters, digits, underscores or hyphens.
var codePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,63}$`)

// Discipline is a sport in the catalog. Code is immutable and unique; the
// display name and the description are not.
type Discipline struct {
	ID          string
	Code        string
	Name        string
	Description string
	Source      Source
	Active      bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NormalizeCode trims and lowercases a code, so " Football " and "football" are
// the same definition.
func NormalizeCode(code string) string {
	return strings.ToLower(strings.TrimSpace(code))
}

// NormalizeText trims surrounding space from a display name or description.
func NormalizeText(value string) string {
	return strings.TrimSpace(value)
}

// ValidateDefinition returns every invalid field of a definition as a 422
// validation error. It expects already normalized values.
func ValidateDefinition(code, name, description string) error {
	return apperr.Validation(definitionFieldErrors(code, name, description)...)
}

// definitionFieldErrors is the code, name and description check shared by
// disciplines and modalities.
func definitionFieldErrors(code, name, description string) []apperr.FieldError {
	var fields []apperr.FieldError
	switch {
	case code == "":
		fields = append(fields, apperr.FieldError{Field: "code", Detail: "is required"})
	case !codePattern.MatchString(code):
		fields = append(fields, apperr.FieldError{
			Field:  "code",
			Detail: "must be 2-64 characters, start with a letter and use lowercase letters, digits, underscores or hyphens",
		})
	}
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
