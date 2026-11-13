package imageinfo_test

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/ailuracollective/sports/api/internal/platform/imageinfo"
)

func TestDecodeReadsTheHeader(t *testing.T) {
	square := image.NewRGBA(image.Rect(0, 0, 320, 320))
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, square); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	info, err := imageinfo.Decode(pngData.Bytes())
	if err != nil {
		t.Fatalf("Decode(png) error = %v", err)
	}
	if info.MIME != "image/png" || info.Width != 320 || info.Height != 320 || info.Extension() != "png" {
		t.Errorf("Decode(png) = %+v, want a 320 square png", info)
	}

	var jpegData bytes.Buffer
	if err := jpeg.Encode(&jpegData, image.NewRGBA(image.Rect(0, 0, 200, 100)), nil); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	info, err = imageinfo.Decode(jpegData.Bytes())
	if err != nil {
		t.Fatalf("Decode(jpeg) error = %v", err)
	}
	if info.MIME != "image/jpeg" || info.Width != 200 || info.Height != 100 || info.Extension() != "jpg" {
		t.Errorf("Decode(jpeg) = %+v, want a 200x100 jpeg", info)
	}
}

func TestDecodeRejectsTextAndEmptyData(t *testing.T) {
	for _, data := range [][]byte{nil, []byte("not an image")} {
		if _, err := imageinfo.Decode(data); err == nil {
			t.Errorf("Decode(%q) = nil, want an error", data)
		}
	}
}
