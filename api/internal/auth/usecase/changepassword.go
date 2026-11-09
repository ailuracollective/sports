// Package usecase implements the auth account use cases.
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
	changer     PasswordChangeRepository
	revocations RevocationRepository
	hasher      PasswordHasher
	now         func() time.Time
}

// NewChangePassword wires the change-password use case.
func NewChangePassword(users UserRepository, changer PasswordChangeRepository, revocations RevocationRepository, hasher PasswordHasher) *ChangePassword {
	return &ChangePassword{users: users, changer: changer, revocations: revocations, hasher: hasher, now: time.Now}
}

// Execute verifies the current password, then applies the change atomically:
// the new hash and the end of every login session are written in the same
// transaction. The presented access token is revoked explicitly; tokens issued
// before the change are also rejected by the token-version bump.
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

	if err := u.changer.Change(ctx, userID, hash, u.now().UTC()); err != nil {
		return err
	}
	if tokenID != "" {
		if err := u.revocations.Revoke(ctx, tokenID, userID, tokenExpiresAt); err != nil {
			return err
		}
	}
	return nil
}
