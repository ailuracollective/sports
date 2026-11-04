package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// Login authenticates accounts and starts refreshable sessions.
type Login struct {
	users    UserRepository
	hasher   PasswordHasher
	tokens   TokenIssuer
	sessions SessionRepository
	// dummy is a valid hash used to spend the same bcrypt work when the email
	// is unknown, so timing does not reveal which accounts exist.
	dummy string
}

// NewLogin wires the login use case. It hashes the timing-equalizer password
// once at construction with the same hasher (and cost) used for stored
// passwords. Every credential failure then performs exactly one comparison.
func NewLogin(users UserRepository, hasher PasswordHasher, tokens TokenIssuer, sessions SessionRepository) (*Login, error) {
	dummy, err := hasher.Hash("sports-timing-equalizer")
	if err != nil {
		return nil, fmt.Errorf("hash timing equalizer: %w", err)
	}
	return &Login{users: users, hasher: hasher, tokens: tokens, sessions: sessions, dummy: dummy}, nil
}

// Execute checks the credentials, starts a session and returns an access token
// plus the refresh token that renews it. Every credential failure, including an
// unknown email, returns domain.ErrInvalidCredentials.
func (l *Login) Execute(ctx context.Context, email, password string) (TokenPair, error) {
	email = domain.NormalizeEmail(email)
	if email == "" || password == "" {
		_ = l.hasher.Verify(l.dummy, password)
		return TokenPair{}, domain.ErrInvalidCredentials
	}

	user, err := l.users.ByEmail(ctx, email)
	switch {
	case errors.Is(err, apperr.ErrNotFound):
		_ = l.hasher.Verify(l.dummy, password)
		return TokenPair{}, domain.ErrInvalidCredentials
	case err != nil:
		return TokenPair{}, err
	}

	if err := l.hasher.Verify(user.PasswordHash, password); err != nil {
		return TokenPair{}, domain.ErrInvalidCredentials
	}

	session, err := l.sessions.Start(ctx, user.ID)
	if err != nil {
		return TokenPair{}, err
	}
	access, err := l.tokens.Issue(user, session.ID)
	if err != nil {
		_ = l.sessions.Revoke(ctx, session.ID)
		return TokenPair{}, err
	}
	return TokenPair{Access: access, Session: session}, nil
}
