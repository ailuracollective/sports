package media_test

import (
	"errors"
	"testing"
	"time"

	"github.com/ailuracollective/sports/api/internal/platform/media"
)

func validMedia() media.Media {
	return media.Media{
		OwnerType:  media.OwnerAthlete,
		OwnerID:    "athlete-1",
		Collection: media.CollectionPhoto,
		Disk:       media.DiskGCS,
		Path:       "athletes/athlete-1/photo",
		FileName:   "photo.webp",
		MIMEType:   "image/webp",
		Size:       1024,
		Width:      512,
		Height:     512,
	}
}

func TestValidateAcceptsAFileAndADocument(t *testing.T) {
	if err := validMedia().Validate(); err != nil {
		t.Errorf("Validate(image) error = %v", err)
	}
	document := validMedia()
	document.Collection = "document"
	document.Path = "athletes/athlete-1/document"
	document.MIMEType = "application/pdf"
	document.Width, document.Height = 0, 0
	if err := document.Validate(); err != nil {
		t.Errorf("Validate(document) error = %v", err)
	}
}

func TestValidateRejectsBrokenRecords(t *testing.T) {
	for _, tc := range []struct {
		name  string
		apply func(*media.Media)
	}{
		{name: "owner type", apply: func(m *media.Media) { m.OwnerType = "" }},
		{name: "owner id", apply: func(m *media.Media) { m.OwnerID = " " }},
		{name: "collection", apply: func(m *media.Media) { m.Collection = "Photo" }},
		{name: "disk", apply: func(m *media.Media) { m.Disk = "" }},
		{name: "absolute path", apply: func(m *media.Media) { m.Path = "/photo" }},
		{name: "traversal", apply: func(m *media.Media) { m.Path = "athletes/../photo" }},
		{name: "mime", apply: func(m *media.Media) { m.MIMEType = "" }},
		{name: "size", apply: func(m *media.Media) { m.Size = 0 }},
		{name: "dimensions", apply: func(m *media.Media) { m.Width = -1 }},
	} {
		item := validMedia()
		tc.apply(&item)
		if err := item.Validate(); !errors.Is(err, media.ErrInvalid) {
			t.Errorf("%s: Validate() error = %v, want ErrInvalid", tc.name, err)
		}
	}
}

func TestResourcesCarryTheVersionAndSurviveASignFailure(t *testing.T) {
	item := validMedia()
	item.ID = "media-1"
	item.UpdatedAt = time.Date(2026, 11, 12, 10, 0, 0, 0, time.UTC)

	resources := media.Resources([]media.Media{item}, func(media.Media) (string, error) {
		return "https://bucket/photo?sig=1", nil
	})
	if len(resources) != 1 {
		t.Fatalf("Resources() = %d items, want 1", len(resources))
	}
	got := resources[0]
	if got.Collection != "photo" || got.URL != "https://bucket/photo?sig=1" {
		t.Errorf("resource = %+v, want the signed photo", got)
	}
	if got.UpdatedAt != "2026-11-12T10:00:00Z" {
		t.Errorf("updated_at = %q, want RFC3339", got.UpdatedAt)
	}

	failed := media.Resources([]media.Media{item}, func(media.Media) (string, error) {
		return "", errors.New("sign failed")
	})
	if len(failed) != 1 || failed[0].URL != "" || failed[0].Collection != "photo" {
		t.Errorf("Resources() after sign failure = %+v, want the record with an empty URL", failed)
	}
}

func TestImageShapeMatchesEachCollection(t *testing.T) {
	if err := media.ImageShape(media.CollectionPhoto, 384, 512); err != nil {
		t.Errorf("ImageShape(photo 384x512) error = %v", err)
	}
	if err := media.ImageShape(media.CollectionCrest, 512, 512); err != nil {
		t.Errorf("ImageShape(crest 512x512) error = %v", err)
	}
	for _, tc := range []struct {
		name   string
		coll   media.Collection
		width  int
		height int
	}{
		{name: "photo square", coll: media.CollectionPhoto, width: 512, height: 512},
		{name: "photo too small", coll: media.CollectionPhoto, width: 64, height: 85},
		{name: "crest portrait", coll: media.CollectionCrest, width: 384, height: 512},
	} {
		if err := media.ImageShape(tc.coll, tc.width, tc.height); err == nil {
			t.Errorf("%s: ImageShape() = nil, want an error", tc.name)
		}
	}
}
