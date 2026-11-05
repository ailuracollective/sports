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

// ErrInvalidResetToken reports a missing, expired or already used password
// reset token.
var ErrInvalidResetToken = errors.New("invalid password reset token")

// ErrInvalidCurrentPassword reports a password change whose current password
// does not match the stored one.
var ErrInvalidCurrentPassword = errors.New("invalid current password")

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

// Role is the authorization level of an account. Roles are read from the
// database on every request, never from the access token.
type Role string

const (
	// RoleUser is the role of a regular account: it may use the self-service
	// authentication routes.
	RoleUser Role = "user"
	// RoleAdmin may use every admin route in addition to the user routes.
	RoleAdmin Role = "admin"
	// DefaultRole is the role every new account gets.
	DefaultRole = RoleUser
)

// Valid reports whether r is a role the API knows.
func (r Role) Valid() bool {
	return r == RoleUser || r == RoleAdmin
}

// User is an account. PasswordHash is a bcrypt hash; the plain password is
// never stored.
type User struct {
	ID           string
	Email        string
	Name         string
	PasswordHash string
	// Role is the authorization level. New accounts start as DefaultRole; it
	// changes outside the registration flow.
	Role Role
	// TokenVersion is bumped whenever the password changes. Access tokens carry
	// the version they were issued with, so older ones stop authenticating.
	TokenVersion int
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
	fields := emailFields("email", email)
	fields = append(fields, nameFields(name)...)
	fields = append(fields, passwordFields("password", password)...)
	return apperr.Validation(fields...)
}

// ValidateEmail returns the format violations of email in a 422 error. It
// expects an already normalized address.
func ValidateEmail(field, email string) error {
	return apperr.Validation(emailFields(field, email)...)
}

// ValidatePassword returns the password policy violations in a 422 error.
func ValidatePassword(field, password string) error {
	return apperr.Validation(passwordFields(field, password)...)
}

func emailFields(field, email string) []apperr.FieldError {
	switch {
	case email == "":
		return []apperr.FieldError{{Field: field, Detail: "is required"}}
	case len(email) > MaxEmailLength:
		return []apperr.FieldError{{Field: field, Detail: "must be at most 254 characters"}}
	case !validEmail(email):
		return []apperr.FieldError{{Field: field, Detail: "must be a valid email address"}}
	}
	return nil
}

func nameFields(name string) []apperr.FieldError {
	switch {
	case name == "":
		return []apperr.FieldError{{Field: "name", Detail: "is required"}}
	case utf8.RuneCountInString(name) > MaxNameLength:
		return []apperr.FieldError{{Field: "name", Detail: "must be at most 120 characters"}}
	}
	return nil
}

func passwordFields(field, password string) []apperr.FieldError {
	switch {
	case password == "":
		return []apperr.FieldError{{Field: field, Detail: "is required"}}
	case len(password) < MinPasswordLength:
		return []apperr.FieldError{{Field: field, Detail: "must be at least 8 characters"}}
	case len(password) > MaxPasswordLength:
		return []apperr.FieldError{{Field: field, Detail: "must be at most 72 bytes"}}
	}
	return nil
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
