package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
)

func TestListUsers(t *testing.T) {
	want := []domain.User{
		{ID: "1", Email: "ada@example.com"},
		{ID: "2", Email: "grace@example.com"},
	}
	list, err := NewListUsers(&fakeUserRepository{users: want}).Execute(context.Background())
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(list) != len(want) {
		t.Fatalf("len(list) = %d, want %d", len(list), len(want))
	}
	for i := range want {
		if list[i].ID != want[i].ID {
			t.Errorf("list[%d].ID = %q, want %q", i, list[i].ID, want[i].ID)
		}
	}
}

func TestListUsersReturnsRepositoryError(t *testing.T) {
	wantErr := errors.New("database is down")
	_, err := NewListUsers(&fakeUserRepository{listErr: wantErr}).Execute(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
}
