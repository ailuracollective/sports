package memory

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/disk"
)

func req(name string) disk.CreateRequest {
	return disk.CreateRequest{
		Name:   name,
		Zone:   "us-central1-a",
		SizeGB: 100,
		Type:   disk.DiskTypeSSD,
	}
}

func TestCreateAndGet(t *testing.T) {
	m := New()
	d, err := m.Create(context.Background(), req("data-disk"))
	if err != nil {
		t.Fatal(err)
	}
	if d.Name != "data-disk" || d.Status != disk.DiskStatusReady {
		t.Fatalf("unexpected disk: %+v", d)
	}
	got, err := m.Get(context.Background(), "data-disk", "us-central1-a")
	if err != nil || got.SizeGB != 100 {
		t.Fatalf("get failed: %v %+v", err, got)
	}
}

func TestCreate_AlreadyExists(t *testing.T) {
	m := New()
	m.Create(context.Background(), req("data-disk"))
	_, err := m.Create(context.Background(), req("data-disk"))
	if !errors.Is(err, disk.ErrAlreadyExists) {
		t.Fatalf("expected ErrAlreadyExists, got %v", err)
	}
}

func TestCreate_Invalid(t *testing.T) {
	m := New()
	bad := req("")
	_, err := m.Create(context.Background(), bad)
	if !errors.Is(err, disk.ErrInvalidDisk) {
		t.Fatalf("expected ErrInvalidDisk, got %v", err)
	}
}

func TestGet_NotFound(t *testing.T) {
	m := New()
	_, err := m.Get(context.Background(), "nope", "us-central1-a")
	if !errors.Is(err, disk.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestDelete(t *testing.T) {
	m := New()
	m.Create(context.Background(), req("data-disk"))
	if err := m.Delete(context.Background(), "data-disk", "us-central1-a"); err != nil {
		t.Fatal(err)
	}
	if err := m.Delete(context.Background(), "data-disk", "us-central1-a"); !errors.Is(err, disk.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestList(t *testing.T) {
	m := New()
	m.Create(context.Background(), req("a-disk"))
	m.Create(context.Background(), req("b-disk"))
	list, err := m.List(context.Background(), "us-central1-a")
	if err != nil || len(list) != 2 {
		t.Fatalf("list failed: %v len=%d", err, len(list))
	}
	all, _ := m.List(context.Background(), "")
	if len(all) != 2 {
		t.Fatalf("all zones len=%d", len(all))
	}
}

func TestResize(t *testing.T) {
	m := New()
	m.Create(context.Background(), req("data-disk"))
	d, err := m.Resize(context.Background(), "data-disk", "us-central1-a", 200)
	if err != nil || d.SizeGB != 200 {
		t.Fatalf("resize failed: %v %+v", err, d)
	}
	// shrink is a conflict
	if _, err := m.Resize(context.Background(), "data-disk", "us-central1-a", 50); !errors.Is(err, disk.ErrConflict) {
		t.Fatalf("expected ErrConflict, got %v", err)
	}
}

func TestResize_NotFound(t *testing.T) {
	m := New()
	if _, err := m.Resize(context.Background(), "nope", "us-central1-a", 200); !errors.Is(err, disk.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestContextCancellation(t *testing.T) {
	m := New()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.Create(ctx, req("data-disk")); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected Canceled, got %v", err)
	}
}

func TestFailWith(t *testing.T) {
	m := New()
	m.FailWith(disk.ErrUnavailable)
	if _, err := m.Create(context.Background(), req("data-disk")); !errors.Is(err, disk.ErrUnavailable) {
		t.Fatalf("expected ErrUnavailable, got %v", err)
	}
}

func TestConcurrent(t *testing.T) {
	m := New()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			name := "disk-" + string(rune('a'+i%26))
			m.Create(context.Background(), req(name))
			m.Get(context.Background(), name, "us-central1-a")
			m.List(context.Background(), "us-central1-a")
		}(i)
	}
	wg.Wait()

	if _, err := m.List(context.Background(), "us-central1-a"); err != nil {
		t.Fatalf("list after concurrent use failed: %v", err)
	}
}
