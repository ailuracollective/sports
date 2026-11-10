package adapter

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/ailuracollective/sports/api/internal/platform/database"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/auth/usecase"
)

// opaqueTokenBytes is the entropy of an opaque token (refresh or reset).
const opaqueTokenBytes = 32

// refreshTokenModel is one refresh token of a login session. Only the SHA-256
// hash of the token is stored, and rotated tokens stay as revoked rows until
// they expire so a replay can be detected.
type refreshTokenModel struct {
	bun.BaseModel `bun:"table:refresh_tokens,alias:rt"`

	TokenHash string     `bun:",pk,type:text"`
	SessionID string     `bun:",notnull,type:text"`
	UserID    string     `bun:",notnull,type:text"`
	ExpiresAt time.Time  `bun:",notnull,type:timestamp"`
	CreatedAt time.Time  `bun:",notnull,type:timestamp"`
	RevokedAt *time.Time `bun:",type:timestamp"`
}

// SessionRepository stores refreshable login sessions.
type SessionRepository struct {
	db  bun.IDB
	ttl time.Duration
	now func() time.Time
}

// NewSessionRepository returns the session repository. ttl is the lifetime of
// each refresh token.
func NewSessionRepository(db *bun.DB, ttl time.Duration) *SessionRepository {
	return &SessionRepository{db: db, ttl: ttl, now: time.Now}
}

// WithTx returns a repository that writes through the given transaction.
func (r *SessionRepository) WithTx(tx bun.Tx) *SessionRepository {
	return &SessionRepository{db: tx, ttl: r.ttl, now: r.now}
}

// Start creates a session and returns its first refresh token.
func (r *SessionRepository) Start(ctx context.Context, userID string) (usecase.Session, error) {
	now := r.now().UTC()
	raw, hash, err := newOpaqueToken()
	if err != nil {
		return usecase.Session{}, err
	}

	expiresAt := now.Add(r.ttl)
	session := usecase.Session{
		ID:               uuid.NewString(),
		UserID:           userID,
		RefreshToken:     raw,
		RefreshExpiresAt: expiresAt,
		RefreshExpiresIn: r.ttl,
	}
	model := refreshTokenModel{
		TokenHash: hash,
		SessionID: session.ID,
		UserID:    userID,
		ExpiresAt: expiresAt,
		CreatedAt: now,
	}
	if _, err := r.db.NewInsert().Model(&model).Exec(ctx); err != nil {
		return usecase.Session{}, fmt.Errorf("start session: %w", err)
	}

	r.prune(ctx, now)
	return session, nil
}

// Rotate consumes refreshToken, revokes it and returns a new token for the same
// session. Replaying an already rotated token revokes the whole session; that
// revocation is committed before the error is returned.
func (r *SessionRepository) Rotate(ctx context.Context, refreshToken string) (usecase.Session, error) {
	if refreshToken == "" {
		return usecase.Session{}, domain.ErrInvalidRefreshToken
	}
	hash := hashToken(refreshToken)
	now := r.now().UTC()

	var session usecase.Session
	reused := false
	err := r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		var model refreshTokenModel
		if err := tx.NewSelect().Model(&model).Where("rt.token_hash = ?", hash).Scan(ctx); err != nil {
			if database.IsNotFound(err) {
				return domain.ErrInvalidRefreshToken
			}
			return fmt.Errorf("find refresh token: %w", err)
		}

		if model.RevokedAt != nil {
			// A rotated token was replayed: revoke the session's live tokens.
			if _, err := tx.NewUpdate().
				Model((*refreshTokenModel)(nil)).
				Set("revoked_at = ?", now).
				Where("session_id = ? AND revoked_at IS NULL", model.SessionID).
				Exec(ctx); err != nil {
				return fmt.Errorf("revoke replayed session: %w", err)
			}
			reused = true
			return nil
		}
		if !now.Before(model.ExpiresAt) {
			return domain.ErrInvalidRefreshToken
		}

		result, err := tx.NewUpdate().
			Model((*refreshTokenModel)(nil)).
			Set("revoked_at = ?", now).
			Where("token_hash = ? AND revoked_at IS NULL", hash).
			Exec(ctx)
		if err != nil {
			return fmt.Errorf("rotate refresh token: %w", err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("rotate refresh token: %w", err)
		}
		if affected != 1 {
			// Another request rotated this token first.
			return domain.ErrInvalidRefreshToken
		}

		raw, newHash, err := newOpaqueToken()
		if err != nil {
			return err
		}
		expiresAt := now.Add(r.ttl)
		next := refreshTokenModel{
			TokenHash: newHash,
			SessionID: model.SessionID,
			UserID:    model.UserID,
			ExpiresAt: expiresAt,
			CreatedAt: now,
		}
		if _, err := tx.NewInsert().Model(&next).Exec(ctx); err != nil {
			return fmt.Errorf("rotate refresh token: %w", err)
		}

		session = usecase.Session{
			ID:               model.SessionID,
			UserID:           model.UserID,
			RefreshToken:     raw,
			RefreshExpiresAt: expiresAt,
			RefreshExpiresIn: r.ttl,
		}
		return nil
	})
	if err != nil {
		return usecase.Session{}, err
	}
	if reused {
		return usecase.Session{}, domain.ErrInvalidRefreshToken
	}

	r.prune(ctx, now)
	return session, nil
}

// Revoke invalidates every live refresh token of the session.
func (r *SessionRepository) Revoke(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return nil
	}
	now := r.now().UTC()
	if _, err := r.db.NewUpdate().
		Model((*refreshTokenModel)(nil)).
		Set("revoked_at = ?", now).
		Where("session_id = ? AND revoked_at IS NULL", sessionID).
		Exec(ctx); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}

	r.prune(ctx, now)
	return nil
}

// RevokeAllForUser invalidates every live refresh token of an account, which
// ends all login sessions.
func (r *SessionRepository) RevokeAllForUser(ctx context.Context, userID string) error {
	if userID == "" {
		return nil
	}
	now := r.now().UTC()
	if _, err := r.db.NewUpdate().
		Model((*refreshTokenModel)(nil)).
		Set("revoked_at = ?", now).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Exec(ctx); err != nil {
		return fmt.Errorf("revoke user sessions: %w", err)
	}

	r.prune(ctx, now)
	return nil
}

// prune drops rows that can no longer be used or replayed.
func (r *SessionRepository) prune(ctx context.Context, now time.Time) {
	_, _ = r.db.NewDelete().
		Model((*refreshTokenModel)(nil)).
		Where("expires_at < ?", now).
		Exec(ctx)
}

// newOpaqueToken returns a random opaque token and its storage hash.
func newOpaqueToken() (string, string, error) {
	buf := make([]byte, opaqueTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("generate opaque token: %w", err)
	}
	raw := base64.RawURLEncoding.EncodeToString(buf)
	return raw, hashToken(raw), nil
}

// hashToken hashes a high-entropy token for storage. A plain SHA-256 is
// enough: the input is 256 random bits, so it is not guessable offline.
func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
