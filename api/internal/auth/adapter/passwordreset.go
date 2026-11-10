package adapter

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/platform/database"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// passwordResetTokenModel is one password reset token. Only the SHA-256 hash of
// the token is stored; used rows are kept until they expire so a replay is
// indistinguishable from an unknown token.
type passwordResetTokenModel struct {
	bun.BaseModel `bun:"table:password_reset_tokens,alias:prt"`

	TokenHash string     `bun:",pk,type:text"`
	UserID    string     `bun:",notnull,type:text"`
	ExpiresAt time.Time  `bun:",notnull,type:timestamp"`
	CreatedAt time.Time  `bun:",notnull,type:timestamp"`
	UsedAt    *time.Time `bun:",type:timestamp"`
}

// PasswordResetRepository stores single-use password reset tokens.
type PasswordResetRepository struct {
	db  *bun.DB
	now func() time.Time
}

// NewPasswordResetRepository returns the password reset repository.
func NewPasswordResetRepository(db *bun.DB) *PasswordResetRepository {
	return &PasswordResetRepository{db: db, now: time.Now}
}

// Create stores a hashed token and invalidates the account's outstanding
// tokens, so only the newest email can be used. Expired rows are pruned.
func (r *PasswordResetRepository) Create(ctx context.Context, userID, token string, expiresAt time.Time) error {
	now := r.now().UTC()
	model := passwordResetTokenModel{
		TokenHash: hashToken(token),
		UserID:    userID,
		ExpiresAt: expiresAt.UTC(),
		CreatedAt: now,
	}

	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		if _, err := tx.NewDelete().
			Model((*passwordResetTokenModel)(nil)).
			Where("user_id = ?", userID).
			Exec(ctx); err != nil {
			return fmt.Errorf("invalidate password reset tokens: %w", err)
		}
		if _, err := tx.NewInsert().Model(&model).Exec(ctx); err != nil {
			return fmt.Errorf("create password reset token: %w", err)
		}
		if _, err := tx.NewDelete().
			Model((*passwordResetTokenModel)(nil)).
			Where("expires_at < ?", now).
			Exec(ctx); err != nil {
			return fmt.Errorf("prune password reset tokens: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("create password reset token: %w", err)
	}
	return nil
}

// Consume marks a live token as used and returns its account id. The update is
// atomic, so two concurrent requests cannot consume the same token; a missing,
// expired or already used token yields apperr.ErrNotFound.
func (r *PasswordResetRepository) Consume(ctx context.Context, token string) (string, error) {
	if token == "" {
		return "", fmt.Errorf("consume password reset token: %w", apperr.ErrNotFound)
	}
	now := r.now().UTC()
	hash := hashToken(token)

	result, err := r.db.NewUpdate().
		Model((*passwordResetTokenModel)(nil)).
		Set("used_at = ?", now).
		Where("token_hash = ? AND used_at IS NULL AND expires_at > ?", hash, now).
		Exec(ctx)
	if err != nil {
		return "", fmt.Errorf("consume password reset token: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("consume password reset token: %w", err)
	}
	if affected == 0 {
		return "", fmt.Errorf("consume password reset token: %w", apperr.ErrNotFound)
	}

	var model passwordResetTokenModel
	if err := r.db.NewSelect().
		Model(&model).
		Where("prt.token_hash = ?", hash).
		Scan(ctx); err != nil {
		return "", passwordResetLookupError(err)
	}
	return model.UserID, nil
}

func passwordResetLookupError(err error) error {
	if database.IsNotFound(err) {
		return fmt.Errorf("find password reset token: %w", apperr.ErrNotFound)
	}
	return fmt.Errorf("find password reset token: %w", err)
}
