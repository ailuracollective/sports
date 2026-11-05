package domain

import (
	"errors"
	"strings"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/apperr"
)

func TestAccessNameValidation(t *testing.T) {
	valid := []string{"users.list", "roles.create", "a.b_c-d", "permissions.update"}
	for _, name := range valid {
		if err := ValidatePermission(name, ""); err != nil {
			t.Errorf("ValidatePermission(%q) error = %v", name, err)
		}
	}

	invalid := []string{"", "ab", "Users.list", "1users.list", "users..list", "users list", "users.list."}
	for _, name := range invalid {
		if err := ValidatePermission(name, ""); err == nil {
			t.Errorf("ValidatePermission(%q) error = nil, want a validation error", name)
		}
	}
}

func TestAccessNameTooLong(t *testing.T) {
	name := "a." + strings.Repeat("b", MaxAccessNameLength)
	if err := ValidateRole(name, ""); err == nil {
		t.Fatal("ValidateRole() error = nil, want a length error")
	}
}

func TestDescriptionTooLong(t *testing.T) {
	err := ValidatePermission("users.list", strings.Repeat("x", MaxDescriptionLength+1))
	var invalid *apperr.ValidationError
	if err == nil {
		t.Fatal("ValidatePermission() error = nil, want a validation error")
	}
	if !errors.As(err, &invalid) {
		t.Fatalf("error = %T, want *apperr.ValidationError", err)
	}
	if invalid.Fields[0].Field != "description" {
		t.Errorf("field = %q, want description", invalid.Fields[0].Field)
	}
}

func TestNormalizeAccessNames(t *testing.T) {
	if got, want := NormalizePermissionName("  Users.List "), "users.list"; got != want {
		t.Errorf("NormalizePermissionName() = %q, want %q", got, want)
	}
	if got, want := NormalizeRoleName(" Admin "), "admin"; got != want {
		t.Errorf("NormalizeRoleName() = %q, want %q", got, want)
	}
}

func TestIsBuiltInRole(t *testing.T) {
	for _, name := range []string{RoleAdminName, RoleUserName} {
		if !IsBuiltInRole(name) {
			t.Errorf("IsBuiltInRole(%q) = false, want true", name)
		}
	}
	for _, name := range []string{"support", "", "Admin"} {
		if IsBuiltInRole(name) {
			t.Errorf("IsBuiltInRole(%q) = true, want false", name)
		}
	}
}

func TestCatalogIsUnique(t *testing.T) {
	seen := make(map[string]bool)
	for _, entry := range Catalog() {
		if seen[entry.Name] {
			t.Errorf("duplicate permission %q", entry.Name)
		}
		seen[entry.Name] = true
		if err := ValidatePermission(entry.Name, entry.Description); err != nil {
			t.Errorf("catalog entry %q is invalid: %v", entry.Name, err)
		}
	}
}
