package usecase

import (
	"context"
	"time"
)

// Logout revokes the access token and the session of the current login.
type Logout struct {
	revocations RevocationRepository
	sessions    SessionRepository
}

// NewLogout wires the token-revocation use case.
func NewLogout(revocations RevocationRepository, sessions SessionRepository) *Logout {
	return &Logout{revocations: revocations, sessions: sessions}
}

// Execute revokes the refreshable session first and then the access token. The
// order matters: if the session revocation fails, the access token is still
// valid and the client can retry the logout.
func (l *Logout) Execute(ctx context.Context, tokenID, sessionID, userID string, expiresAt time.Time) error {
	if sessionID != "" {
		if err := l.sessions.Revoke(ctx, sessionID); err != nil {
			return err
		}
	}
	if tokenID == "" || userID == "" {
		return nil
	}
	return l.revocations.Revoke(ctx, tokenID, userID, expiresAt)
}
