package usecase

import (
	"context"
	"errors"
	"testing"
	"time"
)

type revocationCall struct {
	tokenID   string
	userID    string
	expiresAt time.Time
}

type fakeRevocationRepository struct {
	calls []revocationCall
	err   error
}

func (f *fakeRevocationRepository) Revoke(_ context.Context, tokenID, userID string, expiresAt time.Time) error {
	f.calls = append(f.calls, revocationCall{tokenID: tokenID, userID: userID, expiresAt: expiresAt})
	return f.err
}

func (f *fakeRevocationRepository) IsRevoked(context.Context, string) (bool, error) {
	return false, nil
}

func TestLogoutRevokesSessionAndToken(t *testing.T) {
	repo := &fakeRevocationRepository{}
	sessions := &fakeSessionRepository{}
	logout := NewLogout(repo, sessions)
	expiresAt := time.Now().Add(time.Hour)

	if err := logout.Execute(context.Background(), "jti-1", "session-1", "user-1", expiresAt); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if len(sessions.revoked) != 1 || sessions.revoked[0] != "session-1" {
		t.Errorf("revoked sessions = %v, want [session-1]", sessions.revoked)
	}
	if len(repo.calls) != 1 {
		t.Fatalf("Revoke calls = %d, want 1", len(repo.calls))
	}
	call := repo.calls[0]
	if call.tokenID != "jti-1" || call.userID != "user-1" || !call.expiresAt.Equal(expiresAt) {
		t.Errorf("Revoke call = %+v, want jti-1/user-1/%v", call, expiresAt)
	}
}

func TestLogoutWithoutIdentifiersIsANoop(t *testing.T) {
	repo := &fakeRevocationRepository{}
	sessions := &fakeSessionRepository{}
	logout := NewLogout(repo, sessions)

	if err := logout.Execute(context.Background(), "", "", "user-1", time.Now()); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(repo.calls) != 0 || len(sessions.revoked) != 0 {
		t.Errorf("calls = %d sessions = %v, want none", len(repo.calls), sessions.revoked)
	}
}

func TestLogoutWithoutSessionRevokesOnlyTheToken(t *testing.T) {
	repo := &fakeRevocationRepository{}
	sessions := &fakeSessionRepository{}
	logout := NewLogout(repo, sessions)

	if err := logout.Execute(context.Background(), "jti-1", "", "user-1", time.Now()); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(sessions.revoked) != 0 {
		t.Errorf("revoked sessions = %v, want none", sessions.revoked)
	}
	if len(repo.calls) != 1 {
		t.Errorf("Revoke calls = %d, want 1", len(repo.calls))
	}
}

func TestLogoutStopsWhenSessionRevocationFails(t *testing.T) {
	failure := errors.New("database unavailable")
	repo := &fakeRevocationRepository{}
	sessions := &fakeSessionRepository{revokeErr: failure}
	logout := NewLogout(repo, sessions)

	if err := logout.Execute(context.Background(), "jti-1", "session-1", "user-1", time.Now()); !errors.Is(err, failure) {
		t.Fatalf("Execute() error = %v, want the session failure", err)
	}
	if len(repo.calls) != 0 {
		t.Error("the access token was revoked before the session failure")
	}
}

func TestLogoutPropagatesRevocationFailure(t *testing.T) {
	failure := errors.New("database unavailable")
	sessions := &fakeSessionRepository{}
	logout := NewLogout(&fakeRevocationRepository{err: failure}, sessions)

	if err := logout.Execute(context.Background(), "jti-1", "session-1", "user-1", time.Now()); !errors.Is(err, failure) {
		t.Fatalf("Execute() error = %v, want the revocation failure", err)
	}
	if len(sessions.revoked) != 1 {
		t.Errorf("revoked sessions = %v, want [session-1]", sessions.revoked)
	}
}
