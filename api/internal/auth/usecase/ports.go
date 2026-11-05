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
	// List returns every account.
	List(ctx context.Context) ([]domain.User, error)
	// Role returns the account's current role.
	Role(ctx context.Context, userID string) (domain.Role, error)
	// SetRoleByEmail changes the role of the account with the given normalized
	// email.
	SetRoleByEmail(ctx context.Context, email string, role domain.Role) error
	// UpdatePassword stores a new password hash and bumps the token version.
	UpdatePassword(ctx context.Context, userID, passwordHash string, changedAt time.Time) error
	// TokenVersion returns the version access tokens must carry to be valid.
	TokenVersion(ctx context.Context, userID string) (int, error)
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
	// RevokeAllForUser invalidates every live session of an account.
	RevokeAllForUser(ctx context.Context, userID string) error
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

// PasswordResetRepository stores single-use password reset tokens. Create
// invalidates the account's outstanding tokens and Consume returns
// apperr.ErrNotFound for a missing, expired or already used token.
type PasswordResetRepository interface {
	Create(ctx context.Context, userID, token string, expiresAt time.Time) error
	Consume(ctx context.Context, token string) (string, error)
}

// PasswordResetNotifier delivers a password reset token to an account.
type PasswordResetNotifier interface {
	SendPasswordReset(ctx context.Context, to, name, token string, expiresAt time.Time) error
}
