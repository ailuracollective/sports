package usecase

import (
	"context"
	"time"
)

// Logout revokes the access token of the current session.
type Logout struct {
	revocations RevocationRepository
}

// NewLogout wires the token-revocation use case.
func NewLogout(revocations RevocationRepository) *Logout {
	return &Logout{revocations: revocations}
}

// Execute revokes tokenID until expiresAt. A token without an id has nothing to
// revoke and is a no-op; the authenticator rejects such tokens before this use
// case runs.
func (l *Logout) Execute(ctx context.Context, tokenID, userID string, expiresAt time.Time) error {
	if tokenID == "" || userID == "" {
		return nil
	}
	return l.revocations.Revoke(ctx, tokenID, userID, expiresAt)
}
