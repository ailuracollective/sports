package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

func TestPromoteAdmins(t *testing.T) {
	repo := &fakeUserRepository{notFound: map[string]bool{"ghost@example.com": true}}

	missing, err := NewPromoteAdmins(repo).Execute(context.Background(), []string{
		"Admin@Example.com ",
		"ghost@example.com",
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if len(missing) != 1 || missing[0] != "ghost@example.com" {
		t.Fatalf("missing = %v, want [ghost@example.com]", missing)
	}
	if len(repo.roleUpdates) != 2 {
		t.Fatalf("role updates = %d, want 2", len(repo.roleUpdates))
	}
	if got, want := repo.roleUpdates[0].email, "admin@example.com"; got != want {
		t.Errorf("promoted email = %q, want normalized %q", got, want)
	}
	if got, want := repo.roleUpdates[0].role, domain.RoleAdmin; got != want {
		t.Errorf("role = %q, want %q", got, want)
	}
}

func TestPromoteAdminsReturnsRepositoryError(t *testing.T) {
	wantErr := errors.New("database is down")
	repo := &fakeUserRepository{setRoleErr: wantErr}

	_, err := NewPromoteAdmins(repo).Execute(context.Background(), []string{"ada@example.com"})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
}
