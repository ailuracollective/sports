package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func TestLoginIssuesToken(t *testing.T) {
	users := &fakeUserRepository{byEmail: domain.User{
		ID: "user-1", Email: "ada@example.com", PasswordHash: "hash:supersecret",
	}}
	hasher := &fakePasswordHasher{}
	want := Token{ID: "token-1", Value: "signed", ExpiresIn: time.Hour}
	tokens := &fakeTokenIssuer{token: want}
	login := NewLogin(users, hasher, tokens)

	got, err := login.Execute(context.Background(), "  Ada@Example.COM ", "supersecret")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got != want {
		t.Errorf("token = %+v, want %+v", got, want)
	}
	if len(tokens.issued) != 1 || tokens.issued[0].ID != "user-1" {
		t.Fatalf("issued = %+v, want the authenticated account", tokens.issued)
	}
}

func TestLoginRejectsWrongPassword(t *testing.T) {
	users := &fakeUserRepository{byEmail: domain.User{ID: "user-1", PasswordHash: "hash:supersecret"}}
	hasher := &fakePasswordHasher{}
	tokens := &fakeTokenIssuer{}
	login := NewLogin(users, hasher, tokens)

	_, err := login.Execute(context.Background(), "ada@example.com", "wrong")
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("Execute() error = %v, want domain.ErrInvalidCredentials", err)
	}
	if len(tokens.issued) != 0 {
		t.Error("a token was issued for invalid credentials")
	}
}

func TestLoginRejectsUnknownEmailWithoutLeakingIt(t *testing.T) {
	users := &fakeUserRepository{emailErr: apperr.ErrNotFound}
	hasher := &fakePasswordHasher{}
	tokens := &fakeTokenIssuer{}
	login := NewLogin(users, hasher, tokens)

	_, err := login.Execute(context.Background(), "nobody@example.com", "supersecret")
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("Execute() error = %v, want domain.ErrInvalidCredentials", err)
	}
	if len(hasher.verified) != 1 {
		t.Errorf("Verify calls = %d, want 1 dummy verification", len(hasher.verified))
	}
	if len(tokens.issued) != 0 {
		t.Error("a token was issued for an unknown email")
	}
}

func TestLoginRejectsEmptyCredentials(t *testing.T) {
	hasher := &fakePasswordHasher{}
	login := NewLogin(&fakeUserRepository{}, hasher, &fakeTokenIssuer{})

	if _, err := login.Execute(context.Background(), "", "supersecret"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("Execute() error = %v, want domain.ErrInvalidCredentials", err)
	}
	if len(hasher.verified) != 1 {
		t.Errorf("Verify calls = %d, want 1 dummy verification", len(hasher.verified))
	}
}

func TestLoginPropagatesRepositoryFailure(t *testing.T) {
	failure := errors.New("database unavailable")
	users := &fakeUserRepository{emailErr: failure}
	login := NewLogin(users, &fakePasswordHasher{}, &fakeTokenIssuer{})

	_, err := login.Execute(context.Background(), "ada@example.com", "supersecret")
	if !errors.Is(err, failure) {
		t.Fatalf("Execute() error = %v, want the repository failure", err)
	}
}
