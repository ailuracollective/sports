// Package gcs implements objectstore.Store over a private Google Cloud Storage
// bucket. Signing happens locally with a service-account key; the API never
// proxies object bytes.
package gcs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"

	"github.com/ailuracollective/sports/api/internal/platform/objectstore"
)

// Config describes one private bucket and the service account used to sign
// short-lived URLs.
type Config struct {
	Bucket          string
	CredentialsFile string
	// Endpoint is optional. Set it to a GCS emulator to keep local development
	// off the real bucket; the signed URL uses the same host.
	Endpoint string
}

type serviceAccount struct {
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
}

// Store is the GCS-backed object store.
type Store struct {
	bucket     string
	client     *storage.Client
	accessID   string
	privateKey []byte
	hostname   string
	insecure   bool
}

// New validates cfg and builds a client.
func New(ctx context.Context, cfg Config) (*Store, error) {
	bucket := strings.TrimSpace(cfg.Bucket)
	if bucket == "" {
		return nil, fmt.Errorf("%w: bucket is required", objectstore.ErrInvalid)
	}
	credentialsFile := strings.TrimSpace(cfg.CredentialsFile)
	if credentialsFile == "" {
		return nil, fmt.Errorf("%w: credentials file is required", objectstore.ErrInvalid)
	}
	raw, err := os.ReadFile(credentialsFile)
	if err != nil {
		return nil, fmt.Errorf("read object storage credentials: %w", err)
	}
	var account serviceAccount
	if err := json.Unmarshal(raw, &account); err != nil {
		return nil, fmt.Errorf("parse object storage credentials: %w", err)
	}
	if account.ClientEmail == "" || account.PrivateKey == "" {
		return nil, fmt.Errorf("%w: credentials file needs client_email and private_key", objectstore.ErrInvalid)
	}

	store := &Store{
		bucket:     bucket,
		accessID:   account.ClientEmail,
		privateKey: []byte(account.PrivateKey),
	}
	options := []option.ClientOption{option.WithCredentialsFile(credentialsFile)}
	if endpoint := strings.TrimSpace(cfg.Endpoint); endpoint != "" {
		parsed, err := url.Parse(endpoint)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid endpoint: %v", objectstore.ErrInvalid, err)
		}
		store.hostname = parsed.Host
		store.insecure = parsed.Scheme == "http"
		options = []option.ClientOption{option.WithEndpoint(endpoint), option.WithoutAuthentication()}
	}
	client, err := storage.NewClient(ctx, options...)
	if err != nil {
		return nil, fmt.Errorf("create object storage client: %w", err)
	}
	store.client = client
	return store, nil
}

// SignedUploadURL signs a PUT for one object.
func (s *Store) SignedUploadURL(_ context.Context, key, contentType string, expires time.Duration) (objectstore.SignedURL, error) {
	if err := objectstore.ValidateKey(key); err != nil {
		return objectstore.SignedURL{}, err
	}
	if contentType == "" {
		return objectstore.SignedURL{}, fmt.Errorf("%w: content type is required", objectstore.ErrInvalid)
	}
	expiresAt := time.Now().Add(expires)
	url, err := storage.SignedURL(s.bucket, key, s.options("PUT", contentType, expiresAt, nil))
	if err != nil {
		return objectstore.SignedURL{}, fmt.Errorf("sign upload URL: %w", err)
	}
	return objectstore.SignedURL{
		URL:       url,
		Method:    "PUT",
		Headers:   map[string]string{"Content-Type": contentType},
		ExpiresAt: expiresAt.UTC(),
	}, nil
}

// SignedDownloadURL signs a GET for one object. version is added as a cache
// buster and is part of the signature.
func (s *Store) SignedDownloadURL(_ context.Context, key, version string, expires time.Duration) (objectstore.SignedURL, error) {
	if err := objectstore.ValidateKey(key); err != nil {
		return objectstore.SignedURL{}, err
	}
	query := url.Values{}
	if version != "" {
		query.Set("v", version)
	}
	expiresAt := time.Now().Add(expires)
	url, err := storage.SignedURL(s.bucket, key, s.options("GET", "", expiresAt, query))
	if err != nil {
		return objectstore.SignedURL{}, fmt.Errorf("sign download URL: %w", err)
	}
	return objectstore.SignedURL{
		URL:       url,
		Method:    "GET",
		ExpiresAt: expiresAt.UTC(),
	}, nil
}

// Stat returns the stored object metadata.
func (s *Store) Stat(ctx context.Context, key string) (objectstore.Object, error) {
	if err := objectstore.ValidateKey(key); err != nil {
		return objectstore.Object{}, err
	}
	attrs, err := s.client.Bucket(s.bucket).Object(key).Attrs(ctx)
	if err != nil {
		if errors.Is(err, storage.ErrObjectNotExist) {
			return objectstore.Object{}, objectstore.ErrNotFound
		}
		return objectstore.Object{}, fmt.Errorf("stat object: %w", err)
	}
	return objectstore.Object{Key: key, ContentType: attrs.ContentType, Size: attrs.Size}, nil
}

// ReadRange returns the first bytes of an object, used to inspect an image
// header without downloading the file.
func (s *Store) ReadRange(ctx context.Context, key string, offset, length int64) ([]byte, error) {
	if err := objectstore.ValidateKey(key); err != nil {
		return nil, err
	}
	reader, err := s.client.Bucket(s.bucket).Object(key).NewRangeReader(ctx, offset, length)
	if err != nil {
		if errors.Is(err, storage.ErrObjectNotExist) {
			return nil, objectstore.ErrNotFound
		}
		return nil, fmt.Errorf("read object range: %w", err)
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, length))
	if err != nil {
		return nil, fmt.Errorf("read object range: %w", err)
	}
	return data, nil
}

// Delete removes one object.
func (s *Store) Delete(ctx context.Context, key string) error {
	if err := objectstore.ValidateKey(key); err != nil {
		return err
	}
	if err := s.client.Bucket(s.bucket).Object(key).Delete(ctx); err != nil {
		if errors.Is(err, storage.ErrObjectNotExist) {
			return objectstore.ErrNotFound
		}
		return fmt.Errorf("delete object: %w", err)
	}
	return nil
}

func (s *Store) options(method, contentType string, expiresAt time.Time, query url.Values) *storage.SignedURLOptions {
	options := &storage.SignedURLOptions{
		GoogleAccessID:  s.accessID,
		PrivateKey:      s.privateKey,
		Method:          method,
		Expires:         expiresAt,
		ContentType:     contentType,
		QueryParameters: query,
		Scheme:          storage.SigningSchemeV4,
	}
	if s.hostname != "" {
		options.Hostname = s.hostname
		options.Insecure = s.insecure
		options.Style = storage.PathStyle()
	}
	return options
}
