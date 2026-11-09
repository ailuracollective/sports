// Package domain defines ruleset identities and their revision history.
package domain

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// Lifecycle states stored on a ruleset version. Transitions between them
// belong to the publication slice; here they only gate immutability.
const (
	StateDraft      = "draft"
	StateValidated  = "validated"
	StatePublished  = "published"
	StateSuperseded = "superseded"
)

// The maximum lengths of a ruleset name and description.
const (
	MaxNameLength        = 120
	MaxDescriptionLength = 255
)

// codePattern accepts a stable code: 2 to 64 characters, starting with a
// lowercase letter, then lowercase letters, digits, underscores or hyphens.
var codePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,63}$`)

// Ruleset is a named regulation identity owned by one modality. Code is
// immutable and unique within the modality.
type Ruleset struct {
	ID          string
	ModalityID  string
	Code        string
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// CapabilityValue is the typed configuration of one capability within a
// revision. Version pins the capability schema the parameters were validated
// against, so a later schema bump never reinterprets stored values.
type CapabilityValue struct {
	Code       string
	Version    int
	Parameters map[string]any
}

// Version is one revision of a ruleset: a parameter snapshot plus a lifecycle
// state and the optimistic-concurrency counter. Drafts are editable;
// published and superseded revisions are read-only history.
type Version struct {
	ID           string
	RulesetID    string
	Revision     int
	State        string
	Version      int
	CreatedBy    string
	PublishedBy  string
	PublishedAt  *time.Time
	Capabilities []CapabilityValue
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Editable reports whether this revision still accepts drafts edits.
func (v Version) Editable() bool {
	return v.State == StateDraft
}

// NormalizeCode trims and lowercases a code, so " Fifa " and "fifa" are the
// same definition.
func NormalizeCode(code string) string {
	return strings.ToLower(strings.TrimSpace(code))
}

// NormalizeText trims surrounding space from a display name or description.
func NormalizeText(value string) string {
	return strings.TrimSpace(value)
}

// ValidateDefinition returns every invalid field of a ruleset definition as a
// 422 validation error. It expects already normalized values.
func ValidateDefinition(modalityID, code, name, description string) error {
	var fields []apperr.FieldError
	if modalityID == "" {
		fields = append(fields, apperr.FieldError{Field: "modality", Detail: "is required"})
	}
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
	return apperr.Validation(fields...)
}

// ValidateCapabilities returns every structurally invalid capability entry as
// a 422 validation error. Parameter schemas are checked by the capability
// catalog, not here.
func ValidateCapabilities(values []CapabilityValue) error {
	var fields []apperr.FieldError
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if value.Code == "" {
			fields = append(fields, apperr.FieldError{Field: "capabilities", Detail: "code is required"})
			continue
		}
		if _, ok := seen[value.Code]; ok {
			fields = append(fields, apperr.FieldError{Field: "capabilities", Detail: "duplicate capability " + value.Code})
			continue
		}
		if value.Version < 1 {
			fields = append(fields, apperr.FieldError{Field: "capabilities", Detail: "version must be at least 1 for " + value.Code})
		}
		seen[value.Code] = struct{}{}
	}
	return apperr.Validation(fields...)
}
