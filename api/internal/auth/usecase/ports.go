package usecase

import (
	"context"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

// UserRepository stores accounts. Implementations return apperr.ErrNotFound
// when a lookup matches no account and apperr.ErrConflict when a write reuses
// an email.
type UserRepository interface {
	Create(ctx context.Context, user domain.User) error
	ByEmail(ctx context.Context, email string) (domain.User, error)
	ByID(ctx context.Context, id string) (domain.User, error)
}

// PasswordHasher hashes passwords and verifies them. Verify returns nil only
// when password matches hash.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hash, password string) error
}

// Token is an issued access token.
type Token struct {
	ID        string
	Value     string
	ExpiresAt time.Time
	ExpiresIn time.Duration
}

// TokenIssuer issues access tokens for an authenticated account and session.
type TokenIssuer interface {
	Issue(user domain.User, sessionID string) (Token, error)
}

// Session is a refreshable login session.
type Session struct {
	ID               string
	UserID           string
	RefreshToken     string
	RefreshExpiresAt time.Time
	RefreshExpiresIn time.Duration
}

// SessionRepository creates, rotates and revokes refreshable sessions.
type SessionRepository interface {
	Start(ctx context.Context, userID string) (Session, error)
	Rotate(ctx context.Context, refreshToken string) (Session, error)
	Revoke(ctx context.Context, sessionID string) error
}

// TokenPair is an access token plus the session that can renew it.
type TokenPair struct {
	Access  Token
	Session Session
}

// RevocationRepository records revoked access tokens until they expire and
// reports whether a token id has been revoked.
type RevocationRepository interface {
	Revoke(ctx context.Context, tokenID, userID string, expiresAt time.Time) error
	IsRevoked(ctx context.Context, tokenID string) (bool, error)
}
