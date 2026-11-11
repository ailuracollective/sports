package gcp

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/disk"
)

func TestIntegrationFloci(t *testing.T) {
	endpoint := os.Getenv("FLOCI_GCP_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://127.0.0.1:4588"
	}
	project := os.Getenv("FLOCI_GCP_PROJECT")
	if project == "" {
		project = "floci-local"
	}
	m, err := New(Config{Endpoint: endpoint, Project: project})
	if err != nil {
		t.Fatal(err)
	}
	// skip if emulator not reachable
	if _, err := m.List(context.Background(), "us-central1-a"); err != nil {
		// try a simple get of a non-existent disk to check connectivity
		t.Skipf("floci not reachable at %s: %v", endpoint, err)
	}

	ctx := context.Background()
	zone := "us-central1-a"
	name := "floci-test-disk"

	// cleanup
	_ = m.Delete(ctx, name, zone)

	d, err := m.Create(ctx, disk.CreateRequest{
		Name:   name,
		Zone:   zone,
		SizeGB: 10,
		Type:   disk.DiskTypeSSD,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if d.SizeGB != 10 {
		t.Fatalf("size = %d, want 10", d.SizeGB)
	}

	got, err := m.Get(ctx, name, zone)
	if err != nil || got.Name != name {
		t.Fatalf("get: %v %+v", err, got)
	}

	list, err := m.List(ctx, zone)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	found := false
	for _, dd := range list {
		if dd.Name == name {
			found = true
		}
	}
	if !found {
		t.Fatal("created disk not in list")
	}

	resized, err := m.Resize(ctx, name, zone, 20)
	if err != nil {
		t.Fatalf("resize: %v", err)
	}
	if resized.SizeGB != 20 {
		t.Fatalf("resized size = %d, want 20", resized.SizeGB)
	}

	if err := m.Delete(ctx, name, zone); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := m.Get(ctx, name, zone); !errors.Is(err, disk.ErrNotFound) {
		t.Fatalf("expected not found after delete, got %v", err)
	}
}
