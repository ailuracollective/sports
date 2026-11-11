package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func newTestResetPassword(users *fakeUserRepository, resets *fakePasswordResetRepository, sessions *fakeSessionRepository, hasher *fakePasswordHasher) *ResetPassword {
	useCase := NewResetPassword(users, resets, sessions, hasher)
	useCase.now = func() time.Time { return time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC) }
	return useCase
}

func TestResetPasswordStoresTheNewHashAndRevokesSessions(t *testing.T) {
	users := &fakeUserRepository{}
	resets := &fakePasswordResetRepository{userID: "user-1"}
	sessions := &fakeSessionRepository{}
	hasher := &fakePasswordHasher{}
	useCase := newTestResetPassword(users, resets, sessions, hasher)

	if err := useCase.Execute(context.Background(), "reset-token", "newsupersecret"); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if len(resets.consumed) != 1 || resets.consumed[0] != "reset-token" {
		t.Errorf("consumed = %v, want [reset-token]", resets.consumed)
	}
	if len(sessions.revokedUsers) != 1 || sessions.revokedUsers[0] != "user-1" {
		t.Errorf("revoked users = %v, want [user-1]", sessions.revokedUsers)
	}
	if len(users.passwordUpdates) != 1 {
		t.Fatalf("updates = %+v, want one", users.passwordUpdates)
	}
	update := users.passwordUpdates[0]
	if update.userID != "user-1" || update.hash != "hash:newsupersecret" {
		t.Errorf("update = %+v, want user-1 with the new hash", update)
	}
	if want := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC); !update.changedAt.Equal(want) {
		t.Errorf("changedAt = %v, want %v", update.changedAt, want)
	}
	if update.hash != "hash:newsupersecret" {
		t.Errorf("hash = %q, want the new password hash", update.hash)
	}
}

func TestResetPasswordRejectsWeakPasswordWithoutConsuming(t *testing.T) {
	resets := &fakePasswordResetRepository{userID: "user-1"}
	useCase := newTestResetPassword(&fakeUserRepository{}, resets, &fakeSessionRepository{}, &fakePasswordHasher{})

	err := useCase.Execute(context.Background(), "reset-token", "short")
	var invalid *apperr.ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("Execute() error = %v, want a validation error", err)
	}
	if len(resets.consumed) != 0 {
		t.Errorf("consumed = %v, want the token kept for a valid password", resets.consumed)
	}
}

func TestResetPasswordRejectsEmptyOrUnknownToken(t *testing.T) {
	for _, tt := range []struct {
		name  string
		token string
	}{
		{name: "empty token", token: ""},
		{name: "unknown token", token: "nope"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			resets := &fakePasswordResetRepository{userID: "user-1"}
			if tt.token != "" {
				resets.consumeErr = apperr.ErrNotFound
			}
			useCase := newTestResetPassword(&fakeUserRepository{}, resets, &fakeSessionRepository{}, &fakePasswordHasher{})

			err := useCase.Execute(context.Background(), tt.token, "newsupersecret")
			if !errors.Is(err, domain.ErrInvalidResetToken) {
				t.Fatalf("Execute() error = %v, want domain.ErrInvalidResetToken", err)
			}
		})
	}
}

func TestResetPasswordDoesNotChangeThePasswordWhenSessionRevocationFails(t *testing.T) {
	users := &fakeUserRepository{}
	sessions := &fakeSessionRepository{revokeAllErr: errors.New("database down")}
	useCase := newTestResetPassword(users, &fakePasswordResetRepository{userID: "user-1"}, sessions, &fakePasswordHasher{})

	if err := useCase.Execute(context.Background(), "reset-token", "newsupersecret"); err == nil {
		t.Fatal("Execute() error = nil, want the revocation failure")
	}
	if len(users.passwordUpdates) != 1 {
		t.Errorf("updates = %+v, want the password written before revocation fails", users.passwordUpdates)
	}
}

func TestResetPasswordPropagatesUpdateFailure(t *testing.T) {
	users := &fakeUserRepository{updateErr: errors.New("database down")}
	useCase := newTestResetPassword(users, &fakePasswordResetRepository{userID: "user-1"}, &fakeSessionRepository{}, &fakePasswordHasher{})

	if err := useCase.Execute(context.Background(), "reset-token", "newsupersecret"); err == nil {
		t.Fatal("Execute() error = nil, want the update failure")
	}
}

func TestResetPasswordStopsWhenHashingFails(t *testing.T) {
	sessions := &fakeSessionRepository{}
	useCase := newTestResetPassword(&fakeUserRepository{}, &fakePasswordResetRepository{userID: "user-1"}, sessions, &fakePasswordHasher{hashErr: errors.New("bcrypt down")})

	if err := useCase.Execute(context.Background(), "reset-token", "newsupersecret"); err == nil {
		t.Fatal("Execute() error = nil, want the hashing failure")
	}
	if len(sessions.revokedUsers) != 0 {
		t.Errorf("revoked users = %v, want none", sessions.revokedUsers)
	}
}
