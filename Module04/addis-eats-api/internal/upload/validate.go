package upload

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"

	_ "golang.org/x/image/webp" // lets DecodeConfig read WebP sizes

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api/internal/validator"
)

// MaxDimensionPx guards against decompression bombs (Day 64).
const MaxDimensionPx = 4000

// allowed maps verified MIME types to safe extensions. SVG is intentionally excluded.
var allowed = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// Verified holds the server-generated storage key and verified MIME type.
type Verified struct {
	Key         string
	ContentType string
}

// sniffImage checks magic bytes for JPEG, PNG, and WebP without importing net/http inside internal/.
func sniffImage(head []byte) string {
	switch {
	case len(head) >= 3 && head[0] == 0xFF && head[1] == 0xD8 && head[2] == 0xFF:
		return "image/jpeg"
	case len(head) >= 8 && bytes.Equal(head[:8], []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}):
		return "image/png"
	case len(head) >= 12 && bytes.Equal(head[:4], []byte("RIFF")) && bytes.Equal(head[8:12], []byte("WEBP")):
		return "image/webp"
	default:
		return ""
	}
}

// ValidateImage sniffs magic bytes, rewinds, checks the whitelist, validates
// dimensions from the header, and generates a random storage key (Day 64).
func ValidateImage(rs io.ReadSeeker) (Verified, error) {
	buf := make([]byte, 512)
	n, err := rs.Read(buf)
	if err != nil && err != io.EOF {
		return Verified{}, err
	}

	actual := sniffImage(buf[:n])
	if _, err := rs.Seek(0, io.SeekStart); err != nil {
		return Verified{}, err
	}

	ext, ok := allowed[actual]
	if !ok {
		return Verified{}, &validator.Error{
			Fields: map[string]string{"image": "must be a JPEG, PNG or WebP"},
		}
	}

	// Every accepted type is size-checked from its header, before any pixels are decoded.
	cfg, _, err := image.DecodeConfig(rs)
	if err != nil {
		return Verified{}, &validator.Error{
			Fields: map[string]string{"image": "must be a valid image"},
		}
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > MaxDimensionPx || cfg.Height > MaxDimensionPx {
		return Verified{}, &validator.Error{
			Fields: map[string]string{"image": "dimensions must not exceed 4000x4000"},
		}
	}
	if _, err := rs.Seek(0, io.SeekStart); err != nil {
		return Verified{}, err
	}

	key, err := generateKey(ext)
	if err != nil {
		return Verified{}, err
	}

	return Verified{Key: key, ContentType: actual}, nil
}

func generateKey(ext string) (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate image key: %w", err)
	}
	return hex.EncodeToString(b) + ext, nil
}
