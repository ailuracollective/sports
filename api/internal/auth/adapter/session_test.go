package adapter

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

func TestSessionRepositoryRotatesAndDetectsReplay(t *testing.T) {
	repo := NewSessionRepository(newTestDB(t), time.Hour)
	now := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
	repo.now = func() time.Time { return now }
	ctx := context.Background()

	session, err := repo.Start(ctx, "user-1")
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if session.ID == "" || session.RefreshToken == "" || session.UserID != "user-1" {
		t.Fatalf("session = %+v, want an id, a user and a refresh token", session)
	}
	if got, want := session.RefreshExpiresIn, time.Hour; got != want {
		t.Errorf("RefreshExpiresIn = %s, want %s", got, want)
	}

	rotated, err := repo.Rotate(ctx, session.RefreshToken)
	if err != nil {
		t.Fatalf("Rotate() error = %v", err)
	}
	if rotated.ID != session.ID || rotated.UserID != "user-1" {
		t.Errorf("rotated session = %+v, want the same session and user", rotated)
	}
	if rotated.RefreshToken == session.RefreshToken {
		t.Error("Rotate() returned the same refresh token")
	}

	// Replaying the consumed token revokes the whole session.
	if _, err := repo.Rotate(ctx, session.RefreshToken); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("replayed Rotate() error = %v, want domain.ErrInvalidRefreshToken", err)
	}
	if _, err := repo.Rotate(ctx, rotated.RefreshToken); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("Rotate() after replay error = %v, want domain.ErrInvalidRefreshToken", err)
	}

	// Revoking a session invalidates its current token.
	live, err := repo.Start(ctx, "user-1")
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	if err := repo.Revoke(ctx, live.ID); err != nil {
		t.Fatalf("Revoke() error = %v", err)
	}
	if _, err := repo.Rotate(ctx, live.RefreshToken); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("Rotate() after Revoke() error = %v, want domain.ErrInvalidRefreshToken", err)
	}

	if _, err := repo.Rotate(ctx, "unknown"); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("Rotate(unknown) error = %v, want domain.ErrInvalidRefreshToken", err)
	}
}

func TestSessionRepositoryExpiresTokens(t *testing.T) {
	repo := NewSessionRepository(newTestDB(t), time.Hour)
	now := time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC)
	repo.now = func() time.Time { return now }
	ctx := context.Background()

	session, err := repo.Start(ctx, "user-1")
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	now = now.Add(time.Hour + time.Second)
	if _, err := repo.Rotate(ctx, session.RefreshToken); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("Rotate() of an expired token error = %v, want domain.ErrInvalidRefreshToken", err)
	}
}
