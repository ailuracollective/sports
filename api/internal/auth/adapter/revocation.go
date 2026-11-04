package adapter

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"
)

// revokedTokenModel is a revoked access token. Rows are kept until expires_at so
// a token cannot be reused before its natural expiry.
type revokedTokenModel struct {
	bun.BaseModel `bun:"table:revoked_tokens,alias:rev"`

	TokenID   string    `bun:",pk,type:text"`
	UserID    string    `bun:",notnull,type:text"`
	ExpiresAt time.Time `bun:",notnull,type:timestamp"`
	RevokedAt time.Time `bun:",notnull,type:timestamp"`
}

// RevocationRepository stores revoked access tokens in the database.
type RevocationRepository struct {
	db *bun.DB
}

// NewRevocationRepository returns the token-revocation repository.
func NewRevocationRepository(db *bun.DB) *RevocationRepository {
	return &RevocationRepository{db: db}
}

// Revoke records tokenID as revoked. Revoking the same token twice is a no-op.
// Expired rows are pruned on every call.
func (r *RevocationRepository) Revoke(ctx context.Context, tokenID, userID string, expiresAt time.Time) error {
	now := time.Now().UTC()
	model := revokedTokenModel{
		TokenID:   tokenID,
		UserID:    userID,
		ExpiresAt: expiresAt.UTC(),
		RevokedAt: now,
	}
	if _, err := r.db.NewInsert().Model(&model).On("CONFLICT (token_id) DO NOTHING").Exec(ctx); err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}

	// Best effort: a failed cleanup must not fail the logout.
	_, _ = r.db.NewDelete().Model((*revokedTokenModel)(nil)).Where("expires_at < ?", now).Exec(ctx)
	return nil
}

// IsRevoked reports whether tokenID is in the revocation list.
func (r *RevocationRepository) IsRevoked(ctx context.Context, tokenID string) (bool, error) {
	if tokenID == "" {
		return false, nil
	}
	revoked, err := r.db.NewSelect().
		Model((*revokedTokenModel)(nil)).
		Where("rev.token_id = ?", tokenID).
		Exists(ctx)
	if err != nil {
		return false, fmt.Errorf("check token revocation: %w", err)
	}
	return revoked, nil
}
