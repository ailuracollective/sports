package objectstore_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/objectstore"
	"github.com/ailuracollective/sports/api/internal/platform/objectstore/memory"
)

func TestValidateImage(t *testing.T) {
	for _, tc := range []struct {
		name        string
		contentType string
		size        int64
		max         int64
		wantErr     bool
	}{
		{name: "jpeg", contentType: "image/jpeg", size: 100, max: 200},
		{name: "png", contentType: "image/png", size: 200, max: 200},
		{name: "webp", contentType: "IMAGE/WEBP", size: 1, max: 200},
		{name: "gif rejected", contentType: "image/gif", size: 100, max: 200, wantErr: true},
		{name: "empty rejected", contentType: "", size: 100, max: 200, wantErr: true},
		{name: "zero rejected", contentType: "image/png", size: 0, max: 200, wantErr: true},
		{name: "too large", contentType: "image/png", size: 201, max: 200, wantErr: true},
	} {
		err := objectstore.ValidateImage(tc.contentType, tc.size, tc.max)
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: ValidateImage() error = %v, wantErr %v", tc.name, err, tc.wantErr)
		}
	}
}

func TestMemoryStoreSignsAndRemembersObjects(t *testing.T) {
	store := memory.New("bucket")
	ctx := context.Background()

	upload, err := store.SignedUploadURL(ctx, "athletes/a/photo", "image/png", time.Minute)
	if err != nil {
		t.Fatalf("SignedUploadURL() error = %v", err)
	}
	if upload.Method != "PUT" || !strings.Contains(upload.URL, "athletes/a/photo") {
		t.Errorf("upload = %+v, want a PUT for the key", upload)
	}
	if _, err := store.Stat(ctx, "athletes/a/photo"); !errors.Is(err, objectstore.ErrNotFound) {
		t.Errorf("Stat(before upload) error = %v, want ErrNotFound", err)
	}

	store.Put("athletes/a/photo", "image/png", 120)
	object, err := store.Stat(ctx, "athletes/a/photo")
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if object.ContentType != "image/png" || object.Size != 120 {
		t.Errorf("Stat() = %+v, want the recorded object", object)
	}
	download, err := store.SignedDownloadURL(ctx, "athletes/a/photo", "123", time.Minute)
	if err != nil {
		t.Fatalf("SignedDownloadURL() error = %v", err)
	}
	if download.Method != "GET" || !strings.Contains(download.URL, "v=123") {
		t.Errorf("download = %+v, want a GET with the version", download)
	}
	if err := store.Delete(ctx, "athletes/a/photo"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := store.Stat(ctx, "athletes/a/photo"); !errors.Is(err, objectstore.ErrNotFound) {
		t.Errorf("Stat(after delete) error = %v, want ErrNotFound", err)
	}
}

func TestValidateKeyRejectsTraversal(t *testing.T) {
	for _, key := range []string{"", "/absolute", "../outside", "a/../b"} {
		if err := objectstore.ValidateKey(key); err == nil {
			t.Errorf("ValidateKey(%q) = nil, want an error", key)
		}
	}
	if err := objectstore.ValidateKey("athletes/a/photo"); err != nil {
		t.Errorf("ValidateKey(valid) error = %v", err)
	}
}

func TestMemoryStoreReadsRanges(t *testing.T) {
	store := memory.New("bucket")
	ctx := context.Background()
	store.PutBytes("key", "text/plain", []byte("0123456789"))

	got, err := store.ReadRange(ctx, "key", 2, 3)
	if err != nil {
		t.Fatalf("ReadRange() error = %v", err)
	}
	if string(got) != "234" {
		t.Errorf("ReadRange() = %q, want %q", got, "234")
	}
	got, err = store.ReadRange(ctx, "key", 8, 100)
	if err != nil {
		t.Fatalf("ReadRange(past end) error = %v", err)
	}
	if string(got) != "89" {
		t.Errorf("ReadRange(past end) = %q, want %q", got, "89")
	}
	if _, err := store.ReadRange(ctx, "missing", 0, 1); !errors.Is(err, objectstore.ErrNotFound) {
		t.Errorf("ReadRange(missing) error = %v, want ErrNotFound", err)
	}
}
