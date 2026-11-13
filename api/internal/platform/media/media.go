// Package media records files attached to any record, independent of the slice
// that owns them. The bytes live in an object store; this package owns the
// metadata, the collection a file belongs to and the short-lived URL shape.
//
// It is deliberately generic: a photo and a crest are two collections today,
// and a document is another collection tomorrow. Nothing here assumes an image.
package media

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	// ErrNotFound reports that the owner has no file in that collection.
	ErrNotFound = errors.New("media: not found")
	// ErrInvalid reports a record the library rejects before storing it.
	ErrInvalid = errors.New("media: invalid")
)

// OwnerType is the kind of record a file belongs to.
type OwnerType string

// Collection is the named slot inside an owner. An owner has at most one file
// per collection.
type Collection string

// Owner and collection identifiers. The library accepts any lowercase slug, so
// a new file type does not need a change here; these constants name the slots
// the current slices use.
const (
	OwnerAthlete OwnerType = "athlete"
	OwnerTeam    OwnerType = "team"

	CollectionPhoto Collection = "photo"
	CollectionCrest Collection = "crest"

	// DiskGCS is the disk name recorded for the private object bucket.
	DiskGCS = "gcs"
)

// Media is one stored file. Width and Height are zero for non-image files.
type Media struct {
	ID         string
	OwnerType  OwnerType
	OwnerID    string
	Collection Collection
	Disk       string
	Path       string
	FileName   string
	MIMEType   string
	Size       int64
	Width      int
	Height     int
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// Validate checks the fields the library owns. The caller builds Path.
func (m Media) Validate() error {
	switch {
	case !validSlug(string(m.OwnerType)):
		return fmt.Errorf("%w: invalid owner type", ErrInvalid)
	case strings.TrimSpace(m.OwnerID) == "":
		return fmt.Errorf("%w: owner id is required", ErrInvalid)
	case !validSlug(string(m.Collection)):
		return fmt.Errorf("%w: invalid collection", ErrInvalid)
	case strings.TrimSpace(m.Disk) == "":
		return fmt.Errorf("%w: disk is required", ErrInvalid)
	case strings.TrimSpace(m.Path) == "",
		strings.HasPrefix(m.Path, "/"),
		strings.Contains(m.Path, ".."):
		return fmt.Errorf("%w: invalid path", ErrInvalid)
	case strings.TrimSpace(m.MIMEType) == "":
		return fmt.Errorf("%w: mime type is required", ErrInvalid)
	case m.Size <= 0:
		return fmt.Errorf("%w: size must be positive", ErrInvalid)
	case m.Width < 0 || m.Height < 0:
		return fmt.Errorf("%w: dimensions must not be negative", ErrInvalid)
	}
	return nil
}

// Store stores and reads media metadata. Put upserts by owner and collection,
// so replacing a photo keeps one row per slot.
type Store interface {
	Put(ctx context.Context, item Media) (Media, error)
	// ByOwner returns every file of the owner in collection order.
	ByOwner(ctx context.Context, ownerType OwnerType, ownerID string) ([]Media, error)
	// ByOwners batches ByOwner for a page of records.
	ByOwners(ctx context.Context, ownerType OwnerType, ownerIDs []string) (map[string][]Media, error)
	Delete(ctx context.Context, ownerType OwnerType, ownerID string, collection Collection) error
}

// Resource is the JSON representation of one file inside a record. It is shared
// by every owner so the client reads one shape for photos, crests and future
// documents.
type Resource struct {
	ID         string `json:"id"`
	Collection string `json:"collection"`
	URL        string `json:"url"`
	FileName   string `json:"file_name,omitempty"`
	MIMEType   string `json:"mime_type"`
	Size       int64  `json:"size"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
	UpdatedAt  string `json:"updated_at"`
}

// Resources converts stored media to the response shape. sign may be nil when
// no object store is configured; a signing failure leaves the URL empty instead
// of dropping the record.
func Resources(items []Media, sign func(Media) (string, error)) []Resource {
	resources := make([]Resource, 0, len(items))
	for _, item := range items {
		resource := Resource{
			ID:         item.ID,
			Collection: string(item.Collection),
			FileName:   item.FileName,
			MIMEType:   item.MIMEType,
			Size:       item.Size,
			Width:      item.Width,
			Height:     item.Height,
			UpdatedAt:  item.UpdatedAt.UTC().Format(time.RFC3339),
		}
		if sign != nil {
			if url, err := sign(item); err == nil {
				resource.URL = url
			}
		}
		resources = append(resources, resource)
	}
	return resources
}

// ImageShape reports whether width×height matches the shape expected for a
// collection's image. Non-image collections are not validated here.
func ImageShape(collection Collection, width, height int) error {
	if width < minImageSide || width > maxImageSide || height < minImageSide || height > maxImageSide {
		return fmt.Errorf("%w: dimensions must be between %d and %d pixels", ErrInvalid, minImageSide, maxImageSide)
	}
	switch collection {
	case CollectionPhoto:
		if !closeRatio(width, height, 3, 4) {
			return fmt.Errorf("%w: photo must be a 3:4 portrait", ErrInvalid)
		}
	case CollectionCrest:
		if width != height {
			return fmt.Errorf("%w: crest must be square", ErrInvalid)
		}
	}
	return nil
}

const (
	minImageSide = 128
	maxImageSide = 2048
)

// closeRatio reports whether width:height matches num:den within 2%.
func closeRatio(width, height, num, den int) bool {
	if height == 0 {
		return false
	}
	ratio := float64(width) / float64(height)
	want := float64(num) / float64(den)
	return ratio > want*0.98 && ratio < want*1.02
}
func validSlug(value string) bool {
	if value == "" || len(value) > 40 {
		return false
	}
	for i, r := range value {
		switch {
		case r >= 'a' && r <= 'z':
			continue
		case i > 0 && (r >= '0' && r <= '9' || r == '_' || r == '-'):
			continue
		default:
			return false
		}
	}
	return true
}
