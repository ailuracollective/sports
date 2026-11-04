package apperr

import (
	"errors"
	"testing"
)

func TestValidation(t *testing.T) {
	if err := Validation(); err != nil {
		t.Fatalf("Validation() = %v, want nil", err)
	}

	err := Validation(FieldError{Field: "name", Detail: "must not be blank"})
	var invalid *ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("Validation() = %v, want *ValidationError", err)
	}
	if len(invalid.Fields) != 1 || invalid.Fields[0].Field != "name" {
		t.Fatalf("fields = %+v", invalid.Fields)
	}
	if got, want := err.Error(), "validation failed: name must not be blank"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

func TestSentinelsAreDistinct(t *testing.T) {
	if errors.Is(ErrNotFound, ErrConflict) {
		t.Fatal("ErrNotFound and ErrConflict must be distinct")
	}
}
