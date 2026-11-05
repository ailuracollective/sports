package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/ailuracollective/sports/api/internal/auth/domain"
	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func TestCreatePermission(t *testing.T) {
	repo := &fakePermissionRepository{}
	permission, err := NewPermissions(repo).Create(context.Background(), "", " Users.List ", " List accounts ")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if permission.Name != "users.list" {
		t.Errorf("Name = %q, want users.list", permission.Name)
	}
	if permission.Description != "List accounts" {
		t.Errorf("Description = %q, want trimmed", permission.Description)
	}
	if len(repo.created) != 1 || repo.created[0].ID != permission.ID {
		t.Fatalf("created = %+v, want the returned permission", repo.created)
	}
}

func TestCreatePermissionRejectsInvalidName(t *testing.T) {
	_, err := NewPermissions(&fakePermissionRepository{}).Create(context.Background(), "", "1users", "")
	var invalid *apperr.ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("Create() error = %v, want a validation error", err)
	}
}

func TestUpdatePermissionKeepsOmittedValues(t *testing.T) {
	repo := &fakePermissionRepository{byID: domain.Permission{
		ID:          "perm-1",
		Name:        "users.list",
		Description: "List accounts",
	}}

	permission, err := NewPermissions(repo).Update(context.Background(), "perm-1", "", "")
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if permission.Name != "users.list" || permission.Description != "List accounts" {
		t.Errorf("permission = %+v, want the stored values", permission)
	}
	if len(repo.updated) != 1 {
		t.Fatalf("updated = %d, want 1", len(repo.updated))
	}
}

func TestUpdatePermissionNormalizesName(t *testing.T) {
	repo := &fakePermissionRepository{byID: domain.Permission{ID: "perm-1", Name: "users.list"}}

	permission, err := NewPermissions(repo).Update(context.Background(), "perm-1", " Users.Read ", "")
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if permission.Name != "users.read" {
		t.Errorf("Name = %q, want users.read", permission.Name)
	}
}

func TestDeletePermission(t *testing.T) {
	repo := &fakePermissionRepository{}
	if err := NewPermissions(repo).Delete(context.Background(), "perm-1"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if len(repo.deleted) != 1 || repo.deleted[0] != "perm-1" {
		t.Errorf("deleted = %v, want [perm-1]", repo.deleted)
	}
}
