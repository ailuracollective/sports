package disk

import (
	"errors"
	"testing"
)

func TestValidateCreateRequest_Valid(t *testing.T) {
	req := CreateRequest{
		Name:   "data-disk",
		Zone:   "us-central1-a",
		SizeGB: 100,
		Type:   DiskTypeSSD,
	}
	if err := ValidateCreateRequest(req); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateCreateRequest_MissingName(t *testing.T) {
	req := CreateRequest{Zone: "us-central1-a", SizeGB: 100, Type: DiskTypeSSD}
	err := ValidateCreateRequest(req)
	if !errors.Is(err, ErrInvalidDisk) {
		t.Fatalf("expected ErrInvalidDisk, got %v", err)
	}
}

func TestValidateCreateRequest_BadName(t *testing.T) {
	req := CreateRequest{Name: "1bad", Zone: "us-central1-a", SizeGB: 100, Type: DiskTypeSSD}
	if !errors.Is(ValidateCreateRequest(req), ErrInvalidDisk) {
		t.Fatal("expected ErrInvalidDisk")
	}
}

func TestValidateCreateRequest_MissingZone(t *testing.T) {
	req := CreateRequest{Name: "data-disk", SizeGB: 100, Type: DiskTypeSSD}
	if !errors.Is(ValidateCreateRequest(req), ErrInvalidDisk) {
		t.Fatal("expected ErrInvalidDisk")
	}
}

func TestValidateCreateRequest_SizeTooSmall(t *testing.T) {
	req := CreateRequest{Name: "data-disk", Zone: "us-central1-a", SizeGB: 1, Type: DiskTypeSSD}
	if !errors.Is(ValidateCreateRequest(req), ErrInvalidDisk) {
		t.Fatal("expected ErrInvalidDisk")
	}
}

func TestValidateCreateRequest_SizeTooLarge(t *testing.T) {
	req := CreateRequest{Name: "data-disk", Zone: "us-central1-a", SizeGB: MaxDiskSizeGB + 1, Type: DiskTypeSSD}
	if !errors.Is(ValidateCreateRequest(req), ErrInvalidDisk) {
		t.Fatal("expected ErrInvalidDisk")
	}
}

func TestValidateCreateRequest_UnknownType(t *testing.T) {
	req := CreateRequest{Name: "data-disk", Zone: "us-central1-a", SizeGB: 100, Type: "pd-foo"}
	if !errors.Is(ValidateCreateRequest(req), ErrInvalidDisk) {
		t.Fatal("expected ErrInvalidDisk")
	}
}

func TestValidateCreateRequest_TooManyLabels(t *testing.T) {
	labels := make(map[string]string)
	for i := 0; i <= MaxLabels; i++ {
		labels[string(rune('a'+i%26))+string(rune('0'+i%10))] = "v"
	}
	req := CreateRequest{Name: "data-disk", Zone: "us-central1-a", SizeGB: 100, Type: DiskTypeSSD, Labels: labels}
	if !errors.Is(ValidateCreateRequest(req), ErrInvalidDisk) {
		t.Fatal("expected ErrInvalidDisk")
	}
}

func TestValidateResize_Valid(t *testing.T) {
	if err := ValidateResize("data-disk", "us-central1-a", 200); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateResize_Invalid(t *testing.T) {
	cases := []struct {
		name, zone string
		size       int64
	}{
		{"", "us-central1-a", 100},
		{"data-disk", "", 100},
		{"data-disk", "us-central1-a", 1},
	}
	for _, c := range cases {
		if !errors.Is(ValidateResize(c.name, c.zone, c.size), ErrInvalidDisk) {
			t.Fatalf("expected ErrInvalidDisk for %+v", c)
		}
	}
}
