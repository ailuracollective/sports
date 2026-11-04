// Package apperr defines the error vocabulary shared by the API layers.
package apperr

import (
	"errors"
	"strings"
)

var (
	// ErrNotFound reports that a requested resource does not exist.
	ErrNotFound = errors.New("not found")
	// ErrConflict reports that a write collides with an existing resource.
	ErrConflict = errors.New("conflict")
)

// FieldError describes one invalid attribute or relationship.
type FieldError struct {
	Field  string
	Detail string
}

// ValidationError reports every invalid field of a request.
type ValidationError struct {
	Fields []FieldError
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	parts := make([]string, len(e.Fields))
	for i, field := range e.Fields {
		parts[i] = field.Field + " " + field.Detail
	}
	return "validation failed: " + strings.Join(parts, ", ")
}

// Validation returns nil when there are no field errors.
func Validation(fields ...FieldError) error {
	if len(fields) == 0 {
		return nil
	}
	return &ValidationError{Fields: fields}
}
