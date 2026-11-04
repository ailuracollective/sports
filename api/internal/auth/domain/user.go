// Package domain defines the account entity and its rules.
package domain

import (
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// ErrInvalidCredentials reports an email and password that do not match.
var ErrInvalidCredentials = errors.New("invalid credentials")

// ErrInvalidRefreshToken reports a missing, expired, revoked or replayed
// refresh token.
var ErrInvalidRefreshToken = errors.New("invalid refresh token")

const (
	// MinPasswordLength is the shortest password a new account may use.
	MinPasswordLength = 8
	// MaxPasswordLength is the bcrypt input limit, in bytes. bcrypt ignores
	// anything after the first 72 bytes.
	MaxPasswordLength = 72
	// MaxNameLength is the longest display name, in characters.
	MaxNameLength = 120
	// MaxEmailLength is the longest address accepted, per RFC 5321.
	MaxEmailLength = 254
)

// User is an account. PasswordHash is a bcrypt hash; the plain password is
// never stored.
type User struct {
	ID           string
	Email        string
	Name         string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NormalizeEmail trims surrounding space and lowercases the address so logins
// and the unique index are case-insensitive.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// NormalizeName trims surrounding space from a display name.
func NormalizeName(name string) string {
	return strings.TrimSpace(name)
}

// ValidateRegistration returns every invalid field of a new account as a 422
// validation error. It expects already normalized values.
func ValidateRegistration(email, name, password string) error {
	var fields []apperr.FieldError

	switch {
	case email == "":
		fields = append(fields, apperr.FieldError{Field: "email", Detail: "is required"})
	case len(email) > MaxEmailLength:
		fields = append(fields, apperr.FieldError{Field: "email", Detail: "must be at most 254 characters"})
	case !validEmail(email):
		fields = append(fields, apperr.FieldError{Field: "email", Detail: "must be a valid email address"})
	}

	switch {
	case name == "":
		fields = append(fields, apperr.FieldError{Field: "name", Detail: "is required"})
	case utf8.RuneCountInString(name) > MaxNameLength:
		fields = append(fields, apperr.FieldError{Field: "name", Detail: "must be at most 120 characters"})
	}

	switch {
	case password == "":
		fields = append(fields, apperr.FieldError{Field: "password", Detail: "is required"})
	case len(password) < MinPasswordLength:
		fields = append(fields, apperr.FieldError{Field: "password", Detail: "must be at least 8 characters"})
	case len(password) > MaxPasswordLength:
		fields = append(fields, apperr.FieldError{Field: "password", Detail: "must be at most 72 bytes"})
	}

	return apperr.Validation(fields...)
}

// validEmail reports whether email is a bare address, without a display name or
// surrounding whitespace, that net/mail can parse.
func validEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}
	return address.Address == email && strings.Contains(email, "@")
}
