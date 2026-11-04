package usecase

import (
	"context"
	"errors"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// Refresh rotates a refresh token and issues a new access token.
type Refresh struct {
	sessions SessionRepository
	tokens   TokenIssuer
	users    UserRepository
}

// NewRefresh wires the token-renewal use case.
func NewRefresh(sessions SessionRepository, tokens TokenIssuer, users UserRepository) *Refresh {
	return &Refresh{sessions: sessions, tokens: tokens, users: users}
}

// Execute consumes a refresh token, rotates it and returns a new access token
// plus the new refresh token. A replayed or expired token yields
// domain.ErrInvalidRefreshToken. The account is reloaded so the new access
// token carries its current token version.
func (r *Refresh) Execute(ctx context.Context, refreshToken string) (TokenPair, error) {
	if refreshToken == "" {
		return TokenPair{}, domain.ErrInvalidRefreshToken
	}

	session, err := r.sessions.Rotate(ctx, refreshToken)
	if err != nil {
		return TokenPair{}, err
	}

	user, err := r.users.ByID(ctx, session.UserID)
	if err != nil {
		if errors.Is(err, apperr.ErrNotFound) {
			return TokenPair{}, domain.ErrInvalidRefreshToken
		}
		return TokenPair{}, err
	}

	access, err := r.tokens.Issue(user, session.ID)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{Access: access, Session: session}, nil
}
