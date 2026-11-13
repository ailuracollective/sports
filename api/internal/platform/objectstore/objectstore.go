// Package objectstore defines the provider-neutral object storage contract used
// for user media. The API only signs URLs and records object metadata; it never
// proxies bytes between the browser and the bucket.
package objectstore

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	// ErrNotFound reports that the object does not exist.
	ErrNotFound = errors.New("objectstore: not found")
	// ErrInvalid reports a request the contract rejects before contacting the
	// provider.
	ErrInvalid = errors.New("objectstore: invalid request")
	// ErrUnavailable reports a provider failure that a retry may fix.
	ErrUnavailable = errors.New("objectstore: unavailable")
)

// SignedURL is a short-lived capability to access one object directly.
type SignedURL struct {
	URL       string            `json:"url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers,omitempty"`
	ExpiresAt time.Time         `json:"expiresAt"`
}

// Object is the metadata needed to validate a confirmed upload.
type Object struct {
	Key         string
	ContentType string
	Size        int64
}

// Store signs upload and download URLs and reads object metadata. It must be
// safe for concurrent use.
type Store interface {
	SignedUploadURL(ctx context.Context, key, contentType string, expires time.Duration) (SignedURL, error)
	SignedDownloadURL(ctx context.Context, key, version string, expires time.Duration) (SignedURL, error)
	Stat(ctx context.Context, key string) (Object, error)
	// ReadRange returns up to length bytes starting at offset. Callers use it
	// to inspect a header without downloading the whole object.
	ReadRange(ctx context.Context, key string, offset, length int64) ([]byte, error)
	Delete(ctx context.Context, key string) error
}

// Image types accepted for athlete photos and team crests.
var allowedImageTypes = map[string]struct{}{
	"image/jpeg": {},
	"image/png":  {},
	"image/webp": {},
}

// ValidateImage checks a proposed image against the allowed types and size.
func ValidateImage(contentType string, size, maxBytes int64) error {
	contentType = strings.ToLower(strings.TrimSpace(contentType))
	if _, ok := allowedImageTypes[contentType]; !ok {
		return fmt.Errorf("%w: content type must be image/jpeg, image/png or image/webp", ErrInvalid)
	}
	if size <= 0 {
		return fmt.Errorf("%w: size must be positive", ErrInvalid)
	}
	if maxBytes > 0 && size > maxBytes {
		return fmt.Errorf("%w: size must be at most %d bytes", ErrInvalid, maxBytes)
	}
	return nil
}

// ValidateKey rejects empty or parent-traversing keys.
func ValidateKey(key string) error {
	key = strings.TrimSpace(key)
	if key == "" || strings.HasPrefix(key, "/") || strings.Contains(key, "..") {
		return fmt.Errorf("%w: invalid object key", ErrInvalid)
	}
	return nil
}
