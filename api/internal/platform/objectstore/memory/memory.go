// Package memory is an objectstore.Store for tests. It records objects and
// returns deterministic fake signed URLs; it never talks to a network.
package memory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/objectstore"
)

// Store is an in-memory object store.
type Store struct {
	mu      sync.RWMutex
	bucket  string
	objects map[string]objectstore.Object
	data    map[string][]byte
}

// New returns an empty store for one bucket.
func New(bucket string) *Store {
	return &Store{
		bucket:  bucket,
		objects: make(map[string]objectstore.Object),
		data:    make(map[string][]byte),
	}
}

// Put records an object metadata only; tests use it to simulate a completed
// upload when the bytes are irrelevant.
func (s *Store) Put(key, contentType string, size int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = objectstore.Object{Key: key, ContentType: contentType, Size: size}
}

// PutBytes records an object with its content, so tests can exercise header
// checks.
func (s *Store) PutBytes(key, contentType string, content []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.objects[key] = objectstore.Object{Key: key, ContentType: contentType, Size: int64(len(content))}
	s.data[key] = append([]byte(nil), content...)
}

// SignedUploadURL returns a fake URL.
func (s *Store) SignedUploadURL(_ context.Context, key, contentType string, expires time.Duration) (objectstore.SignedURL, error) {
	if err := objectstore.ValidateKey(key); err != nil {
		return objectstore.SignedURL{}, err
	}
	return objectstore.SignedURL{
		URL:       fmt.Sprintf("memory://%s/%s?method=PUT&content_type=%s", s.bucket, key, contentType),
		Method:    "PUT",
		Headers:   map[string]string{"Content-Type": contentType},
		ExpiresAt: time.Now().Add(expires).UTC(),
	}, nil
}

// SignedDownloadURL returns a fake URL.
func (s *Store) SignedDownloadURL(_ context.Context, key, version string, expires time.Duration) (objectstore.SignedURL, error) {
	if err := objectstore.ValidateKey(key); err != nil {
		return objectstore.SignedURL{}, err
	}
	return objectstore.SignedURL{
		URL:       fmt.Sprintf("memory://%s/%s?v=%s", s.bucket, key, version),
		Method:    "GET",
		ExpiresAt: time.Now().Add(expires).UTC(),
	}, nil
}

// Stat returns the recorded object.
func (s *Store) Stat(_ context.Context, key string) (objectstore.Object, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	object, ok := s.objects[key]
	if !ok {
		return objectstore.Object{}, objectstore.ErrNotFound
	}
	return object, nil
}

// ReadRange returns the recorded bytes in the requested window.
func (s *Store) ReadRange(_ context.Context, key string, offset, length int64) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.objects[key]; !ok {
		return nil, objectstore.ErrNotFound
	}
	content := s.data[key]
	if offset < 0 || length < 0 || offset > int64(len(content)) {
		return nil, fmt.Errorf("%w: range outside the object", objectstore.ErrInvalid)
	}
	end := offset + length
	if end > int64(len(content)) {
		end = int64(len(content))
	}
	return append([]byte(nil), content[offset:end]...), nil
}

// Delete removes the recorded object.
func (s *Store) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.objects[key]; !ok {
		return objectstore.ErrNotFound
	}
	delete(s.objects, key)
	delete(s.data, key)
	return nil
}
