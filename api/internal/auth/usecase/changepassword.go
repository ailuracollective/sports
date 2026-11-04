package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// ChangePassword replaces the password of an authenticated account.
type ChangePassword struct {
	users       UserRepository
	sessions    SessionRepository
	revocations RevocationRepository
	hasher      PasswordHasher
	now         func() time.Time
}

// NewChangePassword wires the change-password use case.
func NewChangePassword(users UserRepository, sessions SessionRepository, revocations RevocationRepository, hasher PasswordHasher) *ChangePassword {
	return &ChangePassword{users: users, sessions: sessions, revocations: revocations, hasher: hasher, now: time.Now}
}

// Execute verifies the current password, stores the new hash and ends every
// login session. The presented access token is revoked explicitly; tokens
// issued before the change are also rejected by the password-change cutoff.
func (u *ChangePassword) Execute(ctx context.Context, userID, tokenID string, tokenExpiresAt time.Time, current, next string) error {
	if current == "" {
		return apperr.Validation(apperr.FieldError{Field: "current_password", Detail: "is required"})
	}
	if err := domain.ValidatePassword("new_password", next); err != nil {
		return err
	}

	user, err := u.users.ByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := u.hasher.Verify(user.PasswordHash, current); err != nil {
		return domain.ErrInvalidCurrentPassword
	}
	if current == next {
		return apperr.Validation(apperr.FieldError{Field: "new_password", Detail: "must differ from the current password"})
	}

	hash, err := u.hasher.Hash(next)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	if err := u.sessions.RevokeAllForUser(ctx, userID); err != nil {
		return err
	}
	if err := u.users.UpdatePassword(ctx, userID, hash, u.now().UTC()); err != nil {
		return err
	}
	if tokenID != "" {
		if err := u.revocations.Revoke(ctx, tokenID, userID, tokenExpiresAt); err != nil {
			return err
		}
	}
	return nil
}
