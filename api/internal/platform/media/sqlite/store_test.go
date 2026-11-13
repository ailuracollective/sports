package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	sqlite "github.com/ailuracollective/sports/api/internal/platform/database/sqlite"
	"github.com/ailuracollective/sports/api/internal/platform/media"
	"github.com/ailuracollective/sports/api/internal/platform/media/migrations"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	db, err := sqlite.Open("file:"+uuid.NewString()+"?mode=memory&cache=shared", 1)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := sqlite.Migrate(context.Background(), db, migrations.Migrations()); err != nil {
		t.Fatalf("migrate media: %v", err)
	}
	return New(db)
}

func item(ownerID string, collection media.Collection, path string) media.Media {
	return media.Media{
		OwnerType:  media.OwnerAthlete,
		OwnerID:    ownerID,
		Collection: collection,
		Disk:       media.DiskGCS,
		Path:       path,
		FileName:   string(collection) + ".webp",
		MIMEType:   "image/webp",
		Size:       1024,
		Width:      512,
		Height:     512,
	}
}

func TestPutUpsertsOneRowPerCollection(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()

	first, err := store.Put(ctx, item("athlete-1", media.CollectionPhoto, "athletes/athlete-1/photo"))
	if err != nil {
		t.Fatalf("Put() error = %v", err)
	}
	replacement := item("athlete-1", media.CollectionPhoto, "athletes/athlete-1/photo")
	replacement.Size = 2048
	second, err := store.Put(ctx, replacement)
	if err != nil {
		t.Fatalf("Put(replacement) error = %v", err)
	}
	if second.ID != first.ID {
		t.Errorf("replacement id = %s, want the original %s", second.ID, first.ID)
	}
	if second.Size != 2048 {
		t.Errorf("replacement size = %d, want 2048", second.Size)
	}

	items, err := store.ByOwner(ctx, media.OwnerAthlete, "athlete-1")
	if err != nil {
		t.Fatalf("ByOwner() error = %v", err)
	}
	if len(items) != 1 {
		t.Errorf("ByOwner() = %d items, want 1", len(items))
	}
}

func TestStoreHandlesSeveralCollectionsAndOwners(t *testing.T) {
	store := newTestStore(t)
	ctx := context.Background()
	for _, entry := range []media.Media{
		item("athlete-1", media.CollectionPhoto, "athletes/athlete-1/photo"),
		item("athlete-1", "document", "athletes/athlete-1/document"),
		item("athlete-2", media.CollectionPhoto, "athletes/athlete-2/photo"),
	} {
		if _, err := store.Put(ctx, entry); err != nil {
			t.Fatalf("Put(%s) error = %v", entry.Path, err)
		}
	}

	grouped, err := store.ByOwners(ctx, media.OwnerAthlete, []string{"athlete-1", "athlete-2"})
	if err != nil {
		t.Fatalf("ByOwners() error = %v", err)
	}
	if len(grouped["athlete-1"]) != 2 || len(grouped["athlete-2"]) != 1 {
		t.Errorf("ByOwners() = %+v, want 2 and 1 files", grouped)
	}
	if grouped["athlete-1"][0].Collection != "document" || grouped["athlete-1"][1].Collection != "photo" {
		t.Errorf("ByOwners() order = %v, want collection order", grouped["athlete-1"])
	}

	if err := store.Delete(ctx, media.OwnerAthlete, "athlete-1", "document"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	items, err := store.ByOwner(ctx, media.OwnerAthlete, "athlete-1")
	if err != nil {
		t.Fatalf("ByOwner() error = %v", err)
	}
	if len(items) != 1 || items[0].Collection != media.CollectionPhoto {
		t.Errorf("ByOwner() after delete = %+v, want only the photo", items)
	}
	if err := store.Delete(ctx, media.OwnerAthlete, "athlete-1", "document"); !errors.Is(err, media.ErrNotFound) {
		t.Errorf("Delete(missing) error = %v, want ErrNotFound", err)
	}
}

func TestPutRejectsAnInvalidRecord(t *testing.T) {
	store := newTestStore(t)
	broken := item("athlete-1", media.CollectionPhoto, "/absolute")
	if _, err := store.Put(context.Background(), broken); !errors.Is(err, media.ErrInvalid) {
		t.Errorf("Put(invalid) error = %v, want ErrInvalid", err)
	}
}
