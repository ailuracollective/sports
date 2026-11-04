package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func TestRegisterCreatesAccount(t *testing.T) {
	users := &fakeUserRepository{}
	hasher := &fakePasswordHasher{}
	register := NewRegister(users, hasher)
	fixed := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	register.now = func() time.Time { return fixed }

	user, err := register.Execute(context.Background(), "", " Ada@Example.COM ", " Ada Lovelace ", "supersecret")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if _, err := uuid.Parse(user.ID); err != nil {
		t.Errorf("ID = %q, want a generated UUID", user.ID)
	}
	if got, want := user.Email, "ada@example.com"; got != want {
		t.Errorf("Email = %q, want %q", got, want)
	}
	if got, want := user.Name, "Ada Lovelace"; got != want {
		t.Errorf("Name = %q, want %q", got, want)
	}
	if got, want := user.PasswordHash, "hash:supersecret"; got != want {
		t.Errorf("PasswordHash = %q, want %q", got, want)
	}
	if !user.CreatedAt.Equal(fixed) || !user.UpdatedAt.Equal(fixed) {
		t.Errorf("timestamps = %v/%v, want %v", user.CreatedAt, user.UpdatedAt, fixed)
	}
	if len(users.created) != 1 || users.created[0].ID != user.ID {
		t.Fatalf("created = %+v, want the new account", users.created)
	}
}

func TestRegisterUsesClientID(t *testing.T) {
	register := NewRegister(&fakeUserRepository{}, &fakePasswordHasher{})

	user, err := register.Execute(context.Background(), "0195c0de-0000-7000-8000-000000000001", "ada@example.com", "Ada", "supersecret")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got, want := user.ID, "0195c0de-0000-7000-8000-000000000001"; got != want {
		t.Errorf("ID = %q, want the client id %q", got, want)
	}
}

func TestRegisterRejectsInvalidAccount(t *testing.T) {
	users := &fakeUserRepository{}
	hasher := &fakePasswordHasher{}
	register := NewRegister(users, hasher)

	_, err := register.Execute(context.Background(), "", "nope", "", "short")

	var invalid *apperr.ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("Execute() error = %v, want a validation error", err)
	}
	if len(invalid.Fields) != 3 {
		t.Errorf("invalid fields = %+v, want email, name and password", invalid.Fields)
	}
	if len(hasher.hashed) != 0 || len(users.created) != 0 {
		t.Error("invalid input reached the hasher or the repository")
	}
}

func TestRegisterPropagatesConflict(t *testing.T) {
	users := &fakeUserRepository{createErr: apperr.ErrConflict}
	register := NewRegister(users, &fakePasswordHasher{})

	_, err := register.Execute(context.Background(), "", "ada@example.com", "Ada", "supersecret")
	if !errors.Is(err, apperr.ErrConflict) {
		t.Fatalf("Execute() error = %v, want apperr.ErrConflict", err)
	}
}

func TestRegisterHasherFailure(t *testing.T) {
	hasher := &fakePasswordHasher{hashErr: errors.New("bcrypt unavailable")}
	register := NewRegister(&fakeUserRepository{}, hasher)

	_, err := register.Execute(context.Background(), "", "ada@example.com", "Ada", "supersecret")
	if err == nil || !errors.Is(err, hasher.hashErr) {
		t.Fatalf("Execute() error = %v, want the hasher failure", err)
	}
}

func TestGetUser(t *testing.T) {
	users := &fakeUserRepository{byID: domain.User{ID: "user-1", Email: "ada@example.com"}}
	getUser := NewGetUser(users)

	user, err := getUser.Execute(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if user.ID != "user-1" {
		t.Errorf("ID = %q, want user-1", user.ID)
	}

	if _, err := getUser.Execute(context.Background(), ""); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("Execute(\"\") error = %v, want apperr.ErrNotFound", err)
	}
}
