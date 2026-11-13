package gcs

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeCredentials(t *testing.T, dir string) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	pemKey := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	document, err := json.Marshal(map[string]string{
		"type":           "service_account",
		"project_id":     "sports-test",
		"private_key_id": "test-key",
		"client_email":   "sports@example.iam.gserviceaccount.com",
		"private_key":    string(pemKey),
		"token_uri":      "https://oauth2.googleapis.com/token",
	})
	if err != nil {
		t.Fatalf("marshal credentials: %v", err)
	}
	path := filepath.Join(dir, "service-account.json")
	if err := os.WriteFile(path, document, 0o600); err != nil {
		t.Fatalf("write credentials: %v", err)
	}
	return path
}

func TestSignedURLsUseTheBucketAndVersion(t *testing.T) {
	credentials := writeCredentials(t, t.TempDir())
	store, err := New(context.Background(), Config{Bucket: "media-test", CredentialsFile: credentials})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	upload, err := store.SignedUploadURL(context.Background(), "athletes/a/photo", "image/png", time.Hour)
	if err != nil {
		t.Fatalf("SignedUploadURL() error = %v", err)
	}
	if upload.Method != "PUT" || !strings.Contains(upload.URL, "media-test") || !strings.Contains(upload.URL, "athletes/a/photo") {
		t.Errorf("upload = %+v, want a signed PUT for the bucket key", upload)
	}
	if upload.Headers["Content-Type"] != "image/png" {
		t.Errorf("upload headers = %+v, want Content-Type image/png", upload.Headers)
	}
	download, err := store.SignedDownloadURL(context.Background(), "athletes/a/photo", "123", time.Hour)
	if err != nil {
		t.Fatalf("SignedDownloadURL() error = %v", err)
	}
	if download.Method != "GET" || !strings.Contains(download.URL, "v=123") {
		t.Errorf("download = %+v, want a GET with the version", download)
	}
}

func TestNewRejectsMissingCredentials(t *testing.T) {
	if _, err := New(context.Background(), Config{Bucket: "media-test"}); err == nil {
		t.Error("New() without credentials = nil, want an error")
	}
	if _, err := New(context.Background(), Config{CredentialsFile: "missing.json"}); err == nil {
		t.Error("New() without bucket = nil, want an error")
	}
}
