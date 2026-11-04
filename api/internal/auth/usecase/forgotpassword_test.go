package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func newTestRequestPasswordReset(users *fakeUserRepository, resets *fakePasswordResetRepository, notifier *fakeNotifier) *RequestPasswordReset {
	useCase := NewRequestPasswordReset(users, resets, notifier, 30*time.Minute)
	useCase.now = func() time.Time { return time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC) }
	useCase.newToken = func() (string, error) { return "reset-token", nil }
	return useCase
}

func TestRequestPasswordResetStoresAndSendsToken(t *testing.T) {
	users := &fakeUserRepository{byEmail: domain.User{
		ID: "user-1", Email: "ada@example.com", Name: "Ada",
	}}
	resets := &fakePasswordResetRepository{}
	notifier := &fakeNotifier{}
	useCase := newTestRequestPasswordReset(users, resets, notifier)

	if err := useCase.Execute(context.Background(), "  Ada@Example.COM "); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if len(resets.created) != 1 {
		t.Fatalf("created = %+v, want one token", resets.created)
	}
	created := resets.created[0]
	if created.userID != "user-1" || created.token != "reset-token" {
		t.Errorf("created = %+v, want user-1 with reset-token", created)
	}
	if want := time.Date(2026, 2, 1, 10, 30, 0, 0, time.UTC); !created.expiresAt.Equal(want) {
		t.Errorf("expiresAt = %v, want %v", created.expiresAt, want)
	}

	if len(notifier.sent) != 1 {
		t.Fatalf("sent = %+v, want one email", notifier.sent)
	}
	email := notifier.sent[0]
	if email.to != "ada@example.com" || email.name != "Ada" || email.token != "reset-token" {
		t.Errorf("sent = %+v, want the account and its token", email)
	}
	if !email.expiresAt.Equal(created.expiresAt) {
		t.Errorf("email expiry = %v, want %v", email.expiresAt, created.expiresAt)
	}
}

func TestRequestPasswordResetIgnoresUnknownEmail(t *testing.T) {
	users := &fakeUserRepository{emailErr: apperr.ErrNotFound}
	resets := &fakePasswordResetRepository{}
	notifier := &fakeNotifier{}
	useCase := newTestRequestPasswordReset(users, resets, notifier)

	if err := useCase.Execute(context.Background(), "nobody@example.com"); err != nil {
		t.Fatalf("Execute() error = %v, want nil so the endpoint does not leak", err)
	}
	if len(resets.created) != 0 {
		t.Errorf("created = %+v, want none", resets.created)
	}
	if len(notifier.sent) != 0 {
		t.Errorf("sent = %+v, want none", notifier.sent)
	}
}

func TestRequestPasswordResetRejectsInvalidEmail(t *testing.T) {
	useCase := newTestRequestPasswordReset(&fakeUserRepository{}, &fakePasswordResetRepository{}, &fakeNotifier{})

	err := useCase.Execute(context.Background(), "not-an-email")
	var invalid *apperr.ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("Execute() error = %v, want a validation error", err)
	}
	if len(invalid.Fields) != 1 || invalid.Fields[0].Field != "email" {
		t.Errorf("fields = %+v, want email", invalid.Fields)
	}
}

func TestRequestPasswordResetStopsWhenTokenCannotBeGenerated(t *testing.T) {
	users := &fakeUserRepository{byEmail: domain.User{ID: "user-1"}}
	resets := &fakePasswordResetRepository{}
	useCase := newTestRequestPasswordReset(users, resets, &fakeNotifier{})
	useCase.newToken = func() (string, error) { return "", errors.New("no entropy") }

	if err := useCase.Execute(context.Background(), "ada@example.com"); err == nil {
		t.Fatal("Execute() error = nil, want the generator failure")
	}
	if len(resets.created) != 0 {
		t.Errorf("created = %+v, want none", resets.created)
	}
}

func TestRequestPasswordResetStopsWhenStorageFails(t *testing.T) {
	users := &fakeUserRepository{byEmail: domain.User{ID: "user-1"}}
	resets := &fakePasswordResetRepository{createErr: errors.New("database down")}
	notifier := &fakeNotifier{}
	useCase := newTestRequestPasswordReset(users, resets, notifier)

	if err := useCase.Execute(context.Background(), "ada@example.com"); err == nil {
		t.Fatal("Execute() error = nil, want the storage failure")
	}
	if len(notifier.sent) != 0 {
		t.Errorf("sent = %+v, want none", notifier.sent)
	}
}

func TestRequestPasswordResetPropagatesMailerFailure(t *testing.T) {
	users := &fakeUserRepository{byEmail: domain.User{ID: "user-1"}}
	notifier := &fakeNotifier{err: errors.New("smtp down")}
	useCase := newTestRequestPasswordReset(users, &fakePasswordResetRepository{}, notifier)

	if err := useCase.Execute(context.Background(), "ada@example.com"); err == nil {
		t.Fatal("Execute() error = nil, want the mailer failure")
	}
}
