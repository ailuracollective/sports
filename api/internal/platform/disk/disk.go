// Package disk defines the provider-neutral persistent disk contract shared by
// the API slices.
//
// Business code depends on Manager, never on a GCP client. The GCP
// implementation lives in the disk/gcp subpackage so the provider can be
// replaced without touching features, and an in-memory implementation in
// disk/memory backs tests. A Manager performs one operation at a time: queuing,
// retries, snapshots and attachment are separate concerns and are deliberately
// out of scope. A nil error only means the provider accepted the operation; it
// never claims the disk is attached or mounted.
package disk

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Limits keep one disk within what Compute Engine accepts.
const (
	// MinDiskSizeGB is the smallest persistent disk Compute Engine allows.
	MinDiskSizeGB = 10
	// MaxDiskSizeGB bounds a single disk.
	MaxDiskSizeGB = 65536
	// MaxDiskNameLength bounds a disk name, per Compute Engine.
	MaxDiskNameLength = 63
	// MaxLabels bounds the number of labels on one disk.
	MaxLabels = 64
	// MaxLabelKeyLength bounds one label key.
	MaxLabelKeyLength = 63
	// MaxLabelValueLength bounds one label value.
	MaxLabelValueLength = 63
)

// Disk types accepted by Compute Engine persistent disks.
const (
	DiskTypeStandard  = "pd-standard"
	DiskTypeSSD       = "pd-ssd"
	DiskTypeBalanced  = "pd-balanced"
	DiskTypeExtreme   = "pd-extreme"
	DiskTypeHyperdisk = "hyperdisk-balanced"
)

// Disk statuses reported by Compute Engine.
const (
	DiskStatusCreating = "CREATING"
	DiskStatusReady    = "READY"
	DiskStatusFailed   = "FAILED"
	DiskStatusDeleting = "DELETING"
)

// validDiskTypes is the set of accepted disk types.
var validDiskTypes = map[string]struct{}{
	DiskTypeStandard:  {},
	DiskTypeSSD:       {},
	DiskTypeBalanced:  {},
	DiskTypeExtreme:   {},
	DiskTypeHyperdisk: {},
}

var diskNameRegexp = regexp.MustCompile(`^[a-z]([-a-z0-9]*[a-z0-9])?$`)

var (
	// ErrNotFound reports that the disk does not exist.
	ErrNotFound = errors.New("disk: not found")
	// ErrAlreadyExists reports that a disk with that name already exists in the zone.
	ErrAlreadyExists = errors.New("disk: already exists")
	// ErrInvalidDisk reports a request the contract rejects before any provider
	// is contacted. It is a programming error, not an outage.
	ErrInvalidDisk = errors.New("disk: invalid disk")
	// ErrUnavailable reports that the provider could not serve the operation.
	// Retrying may succeed.
	ErrUnavailable = errors.New("disk: unavailable")
	// ErrConflict reports an optimistic conflict, for example resizing a disk
	// that is still being created.
	ErrConflict = errors.New("disk: conflict")
)

// Disk is one provider-neutral persistent disk.
type Disk struct {
	Name      string            `json:"name"`
	Zone      string            `json:"zone"`
	SizeGB    int64             `json:"sizeGb"`
	Type      string            `json:"type"`
	Status    string            `json:"status"`
	Labels    map[string]string `json:"labels,omitempty"`
	CreatedAt time.Time         `json:"createdAt"`
}

// CreateRequest is the input to Manager.Create.
type CreateRequest struct {
	Name   string            `json:"name"`
	Zone   string            `json:"zone"`
	SizeGB int64             `json:"sizeGb"`
	Type   string            `json:"type"`
	Labels map[string]string `json:"labels,omitempty"`
}

// Manager performs disk operations through one provider. Implementations must
// be safe for concurrent use by multiple goroutines.
type Manager interface {
	// Create creates a new disk. It returns ErrAlreadyExists when a disk with
	// the same name already exists in the zone.
	Create(ctx context.Context, req CreateRequest) (Disk, error)
	// Get returns the disk. It returns ErrNotFound when it does not exist.
	Get(ctx context.Context, name, zone string) (Disk, error)
	// Delete removes the disk. It returns ErrNotFound when it does not exist.
	Delete(ctx context.Context, name, zone string) error
	// List returns the disks in zone. An empty zone returns disks across all
	// zones the provider knows about.
	List(ctx context.Context, zone string) ([]Disk, error)
	// Resize grows (or, where supported, shrinks) the disk and returns the new
	// state. It returns ErrConflict when the disk is not in a resizable state.
	Resize(ctx context.Context, name, zone string, sizeGB int64) (Disk, error)
}

// ValidateCreateRequest reports the first rule req violates as an error wrapping
// ErrInvalidDisk. It is deterministic.
func ValidateCreateRequest(req CreateRequest) error {
	if err := validateName(req.Name); err != nil {
		return err
	}
	if strings.TrimSpace(req.Zone) == "" {
		return fmt.Errorf("%w: zone is required", ErrInvalidDisk)
	}
	if req.SizeGB < MinDiskSizeGB || req.SizeGB > MaxDiskSizeGB {
		return fmt.Errorf("%w: sizeGb must be between %d and %d", ErrInvalidDisk, MinDiskSizeGB, MaxDiskSizeGB)
	}
	if _, ok := validDiskTypes[req.Type]; !ok {
		return fmt.Errorf("%w: unknown disk type %q", ErrInvalidDisk, req.Type)
	}
	if err := validateLabels(req.Labels); err != nil {
		return err
	}
	return nil
}

// ValidateResize reports whether sizeGB is an acceptable new size.
func ValidateResize(name, zone string, sizeGB int64) error {
	if err := validateName(name); err != nil {
		return err
	}
	if strings.TrimSpace(zone) == "" {
		return fmt.Errorf("%w: zone is required", ErrInvalidDisk)
	}
	if sizeGB < MinDiskSizeGB || sizeGB > MaxDiskSizeGB {
		return fmt.Errorf("%w: sizeGb must be between %d and %d", ErrInvalidDisk, MinDiskSizeGB, MaxDiskSizeGB)
	}
	return nil
}

func validateName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidDisk)
	}
	if len(name) > MaxDiskNameLength {
		return fmt.Errorf("%w: name too long", ErrInvalidDisk)
	}
	if !diskNameRegexp.MatchString(name) {
		return fmt.Errorf("%w: name must start with a letter and contain only lowercase letters, digits and hyphens", ErrInvalidDisk)
	}
	return nil
}

func validateLabels(labels map[string]string) error {
	if len(labels) > MaxLabels {
		return fmt.Errorf("%w: too many labels", ErrInvalidDisk)
	}
	for k, v := range labels {
		if len(k) == 0 || len(k) > MaxLabelKeyLength {
			return fmt.Errorf("%w: invalid label key %q", ErrInvalidDisk, k)
		}
		if len(v) > MaxLabelValueLength {
			return fmt.Errorf("%w: invalid label value for %q", ErrInvalidDisk, k)
		}
	}
	return nil
}
