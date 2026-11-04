package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func newTestChangePassword(users *fakeUserRepository, sessions *fakeSessionRepository, revocations *fakeRevocationRepository, hasher *fakePasswordHasher) *ChangePassword {
	useCase := NewChangePassword(users, sessions, revocations, hasher)
	useCase.now = func() time.Time { return time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC) }
	return useCase
}

func TestChangePasswordStoresHashAndRevokesEverything(t *testing.T) {
	users := &fakeUserRepository{byID: domain.User{ID: "user-1", PasswordHash: "hash:oldpassword"}}
	sessions := &fakeSessionRepository{}
	revocations := &fakeRevocationRepository{}
	hasher := &fakePasswordHasher{}
	useCase := newTestChangePassword(users, sessions, revocations, hasher)
	expiresAt := time.Now().Add(time.Hour)

	if err := useCase.Execute(context.Background(), "user-1", "jti-1", expiresAt, "oldpassword", "newpassword"); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if len(sessions.revokedUsers) != 1 || sessions.revokedUsers[0] != "user-1" {
		t.Errorf("revoked users = %v, want [user-1]", sessions.revokedUsers)
	}
	if len(users.passwordUpdates) != 1 {
		t.Fatalf("updates = %+v, want one", users.passwordUpdates)
	}
	if update := users.passwordUpdates[0]; update.hash != "hash:newpassword" || update.userID != "user-1" {
		t.Errorf("update = %+v, want the new hash for user-1", update)
	}
	if len(revocations.calls) != 1 || revocations.calls[0].tokenID != "jti-1" {
		t.Errorf("revocations = %+v, want jti-1", revocations.calls)
	}
}

func TestChangePasswordRejectsWrongCurrentPassword(t *testing.T) {
	users := &fakeUserRepository{byID: domain.User{ID: "user-1", PasswordHash: "hash:oldpassword"}}
	sessions := &fakeSessionRepository{}
	useCase := newTestChangePassword(users, sessions, &fakeRevocationRepository{}, &fakePasswordHasher{})

	err := useCase.Execute(context.Background(), "user-1", "jti-1", time.Now().Add(time.Hour), "guess", "newpassword")
	if !errors.Is(err, domain.ErrInvalidCurrentPassword) {
		t.Fatalf("Execute() error = %v, want domain.ErrInvalidCurrentPassword", err)
	}
	if len(users.passwordUpdates) != 0 || len(sessions.revokedUsers) != 0 {
		t.Error("a failed current-password check changed state")
	}
}

func TestChangePasswordValidatesTheNewPasswordAndCurrentField(t *testing.T) {
	tests := []struct {
		name      string
		current   string
		next      string
		wantField string
	}{
		{name: "missing current", current: "", next: "newpassword", wantField: "current_password"},
		{name: "short new", current: "oldpassword", next: "short", wantField: "new_password"},
		{name: "same password", current: "oldpassword", next: "oldpassword", wantField: "new_password"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := &fakeUserRepository{byID: domain.User{ID: "user-1", PasswordHash: "hash:oldpassword"}}
			useCase := newTestChangePassword(users, &fakeSessionRepository{}, &fakeRevocationRepository{}, &fakePasswordHasher{})

			err := useCase.Execute(context.Background(), "user-1", "jti-1", time.Now().Add(time.Hour), tt.current, tt.next)
			var invalid *apperr.ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("Execute() error = %v, want a validation error", err)
			}
			if len(invalid.Fields) != 1 || invalid.Fields[0].Field != tt.wantField {
				t.Errorf("fields = %+v, want %s", invalid.Fields, tt.wantField)
			}
			if len(users.passwordUpdates) != 0 {
				t.Error("an invalid request updated the password")
			}
		})
	}
}

func TestChangePasswordDoesNotWriteWhenSessionsCannotBeRevoked(t *testing.T) {
	users := &fakeUserRepository{byID: domain.User{ID: "user-1", PasswordHash: "hash:oldpassword"}}
	sessions := &fakeSessionRepository{revokeAllErr: errors.New("database down")}
	useCase := newTestChangePassword(users, sessions, &fakeRevocationRepository{}, &fakePasswordHasher{})

	if err := useCase.Execute(context.Background(), "user-1", "jti-1", time.Now().Add(time.Hour), "oldpassword", "newpassword"); err == nil {
		t.Fatal("Execute() error = nil, want the revocation failure")
	}
	if len(users.passwordUpdates) != 0 {
		t.Errorf("updates = %+v, want none", users.passwordUpdates)
	}
}

func TestChangePasswordPropagatesTokenRevocationFailure(t *testing.T) {
	users := &fakeUserRepository{byID: domain.User{ID: "user-1", PasswordHash: "hash:oldpassword"}}
	revocations := &fakeRevocationRepository{err: errors.New("database down")}
	useCase := newTestChangePassword(users, &fakeSessionRepository{}, revocations, &fakePasswordHasher{})

	if err := useCase.Execute(context.Background(), "user-1", "jti-1", time.Now().Add(time.Hour), "oldpassword", "newpassword"); err == nil {
		t.Fatal("Execute() error = nil, want the revocation failure")
	}
	if len(users.passwordUpdates) != 1 {
		t.Errorf("updates = %+v, want the password already changed", users.passwordUpdates)
	}
}
