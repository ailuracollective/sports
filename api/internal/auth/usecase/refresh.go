package usecase

import (
	"context"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

// Refresh rotates a refresh token and issues a new access token.
type Refresh struct {
	sessions SessionRepository
	tokens   TokenIssuer
}

// NewRefresh wires the token-renewal use case.
func NewRefresh(sessions SessionRepository, tokens TokenIssuer) *Refresh {
	return &Refresh{sessions: sessions, tokens: tokens}
}

// Execute consumes a refresh token, rotates it and returns a new access token
// plus the new refresh token. A replayed or expired token yields
// domain.ErrInvalidRefreshToken.
func (r *Refresh) Execute(ctx context.Context, refreshToken string) (TokenPair, error) {
	if refreshToken == "" {
		return TokenPair{}, domain.ErrInvalidRefreshToken
	}

	session, err := r.sessions.Rotate(ctx, refreshToken)
	if err != nil {
		return TokenPair{}, err
	}

	access, err := r.tokens.Issue(domain.User{ID: session.UserID}, session.ID)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{Access: access, Session: session}, nil
}
