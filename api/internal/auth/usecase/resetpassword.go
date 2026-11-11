package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// ResetPassword replaces a forgotten password using a single-use token.
type ResetPassword struct {
	users    UserRepository
	resets   PasswordResetRepository
	sessions SessionRepository
	hasher   PasswordHasher
	now      func() time.Time
}

// NewResetPassword wires the reset-password use case.
func NewResetPassword(users UserRepository, resets PasswordResetRepository, sessions SessionRepository, hasher PasswordHasher) *ResetPassword {
	return &ResetPassword{users: users, resets: resets, sessions: sessions, hasher: hasher, now: time.Now}
}

// Execute validates the new password before consuming the token, so a client
// can correct a weak password without requesting another email. After consuming
// the token it revokes every login session and stores the new hash. Access
// tokens issued before the change are rejected by the password-change cutoff.
func (u *ResetPassword) Execute(ctx context.Context, token, password string) error {
	if token == "" {
		return domain.ErrInvalidResetToken
	}
	if err := domain.ValidatePassword("password", password); err != nil {
		return err
	}

	userID, err := u.resets.Consume(ctx, token)
	switch {
	case errors.Is(err, apperr.ErrNotFound):
		return domain.ErrInvalidResetToken
	case err != nil:
		return err
	}

	hash, err := u.hasher.Hash(password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	// Write the new password before revoking sessions. A failure while writing
	// leaves the old password and the sessions intact; a failure while
	// revoking only leaves stale sessions, which the password change itself
	// already invalidates through the token version.
	if err := u.users.UpdatePassword(ctx, userID, hash, u.now().UTC()); err != nil {
		return err
	}
	if err := u.sessions.RevokeAllForUser(ctx, userID); err != nil {
		return err
	}
	return nil
}
