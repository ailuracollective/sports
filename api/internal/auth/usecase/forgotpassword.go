package usecase

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// resetTokenBytes is the entropy of a password reset token.
const resetTokenBytes = 32

// RequestPasswordReset emails a single-use password reset token.
type RequestPasswordReset struct {
	users    UserRepository
	resets   PasswordResetRepository
	notifier PasswordResetNotifier
	ttl      time.Duration
	now      func() time.Time
	newToken func() (string, error)
}

// NewRequestPasswordReset wires the forgot-password use case.
func NewRequestPasswordReset(users UserRepository, resets PasswordResetRepository, notifier PasswordResetNotifier, ttl time.Duration) *RequestPasswordReset {
	return &RequestPasswordReset{
		users:    users,
		resets:   resets,
		notifier: notifier,
		ttl:      ttl,
		now:      time.Now,
		newToken: newResetToken,
	}
}

// Execute stores a reset token for the account and emails it. A valid but
// unknown address is not an error and does no work: callers answer the same way
// for every address, so the endpoint cannot be used to enumerate accounts.
func (u *RequestPasswordReset) Execute(ctx context.Context, email string) error {
	email = domain.NormalizeEmail(email)
	if err := domain.ValidateEmail("email", email); err != nil {
		return err
	}

	user, err := u.users.ByEmail(ctx, email)
	switch {
	case errors.Is(err, apperr.ErrNotFound):
		return nil
	case err != nil:
		return err
	}

	token, err := u.newToken()
	if err != nil {
		return fmt.Errorf("generate reset token: %w", err)
	}
	expiresAt := u.now().UTC().Add(u.ttl)
	if err := u.resets.Create(ctx, user.ID, token, expiresAt); err != nil {
		return err
	}
	if err := u.notifier.SendPasswordReset(ctx, user.Email, user.Name, token, expiresAt); err != nil {
		return fmt.Errorf("send password reset email: %w", err)
	}
	return nil
}

// newResetToken returns a 256-bit URL-safe opaque token.
func newResetToken() (string, error) {
	buf := make([]byte, resetTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate reset token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
