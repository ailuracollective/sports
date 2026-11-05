package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func TestPromoteAdmins(t *testing.T) {
	users := &fakeUserRepository{byEmail: domain.User{ID: "user-1"}}
	roles := &fakeRoleRepository{byName: domain.Role{ID: "role-admin", Name: domain.RoleAdminName}}
	access := &fakeUserAccessRepository{}

	missing, err := NewPromoteAdmins(users, roles, access).Execute(context.Background(), []string{"Admin@Example.com "})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(missing) != 0 {
		t.Fatalf("missing = %v, want none", missing)
	}
	if len(access.added) != 1 || access.added[0] != "user-1:role-admin" {
		t.Errorf("added roles = %v, want [user-1:role-admin]", access.added)
	}
}

func TestPromoteAdminsReportsMissingAccounts(t *testing.T) {
	users := &fakeUserRepository{emailErr: apperr.ErrNotFound}
	roles := &fakeRoleRepository{byName: domain.Role{ID: "role-admin", Name: domain.RoleAdminName}}

	missing, err := NewPromoteAdmins(users, roles, &fakeUserAccessRepository{}).Execute(context.Background(), []string{"ghost@example.com"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if len(missing) != 1 || missing[0] != "ghost@example.com" {
		t.Fatalf("missing = %v, want [ghost@example.com]", missing)
	}
}

func TestPromoteAdminsFailsWithoutAdminRole(t *testing.T) {
	roles := &fakeRoleRepository{nameErr: apperr.ErrNotFound}

	_, err := NewPromoteAdmins(&fakeUserRepository{}, roles, &fakeUserAccessRepository{}).
		Execute(context.Background(), []string{"admin@example.com"})
	if !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Execute() error = %v, want not found", err)
	}
}

func TestPromoteAdminsReturnsAssignmentError(t *testing.T) {
	wantErr := errors.New("database is down")
	users := &fakeUserRepository{byEmail: domain.User{ID: "user-1"}}
	roles := &fakeRoleRepository{byName: domain.Role{ID: "role-admin", Name: domain.RoleAdminName}}

	_, err := NewPromoteAdmins(users, roles, &fakeUserAccessRepository{addRoleErr: wantErr}).
		Execute(context.Background(), []string{"admin@example.com"})
	if !errors.Is(err, wantErr) {
		t.Fatalf("Execute() error = %v, want %v", err, wantErr)
	}
}
