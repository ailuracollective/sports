// Package imageinfo reads image headers without decoding the full picture. It
// backs the server-side check that a confirmed upload really is an image of the
// expected shape and size.
package imageinfo

import (
	"bytes"
	"fmt"
	"image"

	// Register the formats the media uploads accept. x/image adds WebP; the
	// standard library only decodes JPEG and PNG.
	_ "golang.org/x/image/webp"
	_ "image/jpeg"
	_ "image/png"
)

// Info is the header metadata of one image.
type Info struct {
	Format string
	MIME   string
	Width  int
	Height int
}

// Decode reads the header at the start of data. data only needs to contain the
// first kilobytes of the file.
func Decode(data []byte) (Info, error) {
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return Info{}, fmt.Errorf("decode image header: %w", err)
	}
	var mime string
	switch format {
	case "jpeg":
		mime = "image/jpeg"
	case "png":
		mime = "image/png"
	case "webp":
		mime = "image/webp"
	default:
		return Info{}, fmt.Errorf("unsupported image format %q", format)
	}
	if config.Width <= 0 || config.Height <= 0 {
		return Info{}, fmt.Errorf("image has no dimensions")
	}
	return Info{Format: format, MIME: mime, Width: config.Width, Height: config.Height}, nil
}

// Extension is the canonical file extension for the decoded format.
func (i Info) Extension() string {
	switch i.Format {
	case "jpeg":
		return "jpg"
	case "webp":
		return "webp"
	default:
		return i.Format
	}
}
