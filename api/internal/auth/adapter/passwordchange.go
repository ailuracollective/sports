package adapter

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

// PasswordChangeRepository stores the new password hash and revokes every
// login session of the account in one transaction, so a password change either
// fully applies or leaves sessions untouched. Run inside the adapter because
// the use case must not open database transactions itself.
type PasswordChangeRepository struct {
	db       *bun.DB
	users    *UserRepository
	sessions *SessionRepository
}

// NewPasswordChangeRepository returns the atomic password-change repository.
func NewPasswordChangeRepository(db *bun.DB, users *UserRepository, sessions *SessionRepository) *PasswordChangeRepository {
	return &PasswordChangeRepository{db: db, users: users, sessions: sessions}
}

// Change writes the new hash and revokes every live refresh token in one
// transaction. A failing write rolls the revocations back, so the account is
// never left logged out around a successful password change.
func (r *PasswordChangeRepository) Change(ctx context.Context, userID, passwordHash string, changedAt time.Time) error {
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if err := r.users.WithTx(tx).UpdatePassword(ctx, userID, passwordHash, changedAt); err != nil {
			return err
		}
		return r.sessions.WithTx(tx).RevokeAllForUser(ctx, userID)
	})
	if err != nil {
		return fmt.Errorf("change password: %w", err)
	}
	return nil
}
