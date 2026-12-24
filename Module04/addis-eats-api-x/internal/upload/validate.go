package upload

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/Amanuel-Fekadu/codeops-portfolio/Module04/addis-eats-api/internal/validator"
)

const (
	MaxDimension = 4000
)

var (
	ErrUnsafePath = errors.New("unsafe upload path")

	// Whitelist: SVG is deliberately excluded (stored XSS vector).
	allowed = map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
	}
)

// ValidateAndKey sniffs magic bytes, rewinds the reader, checks pixel dimensions
// without full decode, and returns a generated key + verified Content-Type.
func ValidateAndKey(r io.ReadSeeker, v *validator.Validator) (key, contentType string, err error) {
	buf := make([]byte, 512)
	n, err := r.Read(buf)
	if err != nil && err != io.EOF {
		return "", "", err
	}
	actual := http.DetectContentType(buf[:n])

	// Rewind so the saved file is not missing its first 512 bytes.
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return "", "", err
	}

	ext, ok := allowed[actual]
	if !ok {
		v.AddError("image", "must be a JPEG, PNG or WebP")
		return "", "", nil
	}

	cfg, _, err := image.DecodeConfig(r)
	if err == nil && (cfg.Width > MaxDimension || cfg.Height > MaxDimension) {
		v.AddError("image", "dimensions must not exceed 4000x4000")
		return "", "", nil
	}

	// Rewind again after DecodeConfig before copying to disk.
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return "", "", err
	}

	id, err := newID()
	if err != nil {
		return "", "", err
	}
	// Shard by first two characters so directories stay small.
	return filepath.Join(id[:2], id+ext), actual, nil
}

// CheckPath is defence in depth behind generated filenames.
func CheckPath(rootDir, key string) error {
	dst := filepath.Join(rootDir, key)
	root := filepath.Clean(rootDir) + string(filepath.Separator)
	if !strings.HasPrefix(dst, root) {
		return ErrUnsafePath
	}
	return nil
}

func newID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
