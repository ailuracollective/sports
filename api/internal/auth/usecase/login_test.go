package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

// newTestLogin builds a login use case, failing the test when the timing
// equalizer cannot be hashed.
func newTestLogin(t *testing.T, users UserRepository, hasher PasswordHasher, tokens TokenIssuer) *Login {
	t.Helper()
	login, err := NewLogin(users, hasher, tokens)
	if err != nil {
		t.Fatalf("NewLogin() error = %v", err)
	}
	return login
}

func TestNewLoginRejectsHasherFailure(t *testing.T) {
	hasher := &fakePasswordHasher{hashErr: errors.New("bcrypt unavailable")}

	if _, err := NewLogin(&fakeUserRepository{}, hasher, &fakeTokenIssuer{}); err == nil {
		t.Fatal("NewLogin() error = nil, want an error so the dummy hash is never empty")
	}
}

func TestLoginIssuesToken(t *testing.T) {
	users := &fakeUserRepository{byEmail: domain.User{
		ID: "user-1", Email: "ada@example.com", PasswordHash: "hash:supersecret",
	}}
	hasher := &fakePasswordHasher{}
	want := Token{ID: "token-1", Value: "signed", ExpiresIn: time.Hour}
	tokens := &fakeTokenIssuer{token: want}
	login := newTestLogin(t, users, hasher, tokens)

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
	login := newTestLogin(t, users, hasher, tokens)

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
	login := newTestLogin(t, users, hasher, tokens)

	_, err := login.Execute(context.Background(), "nobody@example.com", "supersecret")
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("Execute() error = %v, want domain.ErrInvalidCredentials", err)
	}
	if len(hasher.checks) != 1 {
		t.Fatalf("Verify calls = %d, want 1 dummy verification", len(hasher.checks))
	}
	if got, want := hasher.checks[0].hash, "hash:sports-timing-equalizer"; got != want {
		t.Errorf("verified hash = %q, want the dummy %q", got, want)
	}
	if got, want := hasher.checks[0].password, "supersecret"; got != want {
		t.Errorf("verified password = %q, want %q", got, want)
	}
	if len(hasher.hashed) != 1 {
		t.Errorf("Hash calls = %d, want only the constructor dummy", len(hasher.hashed))
	}
	if len(tokens.issued) != 0 {
		t.Error("a token was issued for an unknown email")
	}
}

func TestLoginChecksTheStoredHashForWrongPassword(t *testing.T) {
	users := &fakeUserRepository{byEmail: domain.User{ID: "user-1", PasswordHash: "hash:stored"}}
	hasher := &fakePasswordHasher{}
	login := newTestLogin(t, users, hasher, &fakeTokenIssuer{})

	_, err := login.Execute(context.Background(), "ada@example.com", "guess")
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("Execute() error = %v, want domain.ErrInvalidCredentials", err)
	}
	if len(hasher.checks) != 1 {
		t.Fatalf("Verify calls = %d, want exactly one", len(hasher.checks))
	}
	if got, want := hasher.checks[0].hash, "hash:stored"; got != want {
		t.Errorf("verified hash = %q, want the stored hash %q", got, want)
	}
	if got, want := hasher.checks[0].password, "guess"; got != want {
		t.Errorf("verified password = %q, want %q", got, want)
	}
}

func TestLoginRejectsEmptyCredentials(t *testing.T) {
	hasher := &fakePasswordHasher{}
	login := newTestLogin(t, &fakeUserRepository{}, hasher, &fakeTokenIssuer{})

	if _, err := login.Execute(context.Background(), "", "supersecret"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("Execute() error = %v, want domain.ErrInvalidCredentials", err)
	}
	if len(hasher.checks) != 1 {
		t.Fatalf("Verify calls = %d, want 1 dummy verification", len(hasher.checks))
	}
	if got, want := hasher.checks[0].hash, "hash:sports-timing-equalizer"; got != want {
		t.Errorf("verified hash = %q, want the dummy %q", got, want)
	}
}

func TestLoginPropagatesRepositoryFailure(t *testing.T) {
	failure := errors.New("database unavailable")
	users := &fakeUserRepository{emailErr: failure}
	login := newTestLogin(t, users, &fakePasswordHasher{}, &fakeTokenIssuer{})

	_, err := login.Execute(context.Background(), "ada@example.com", "supersecret")
	if !errors.Is(err, failure) {
		t.Fatalf("Execute() error = %v, want the repository failure", err)
	}
}
