package upload

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"testing"

	"github.com/AMANUEL-FEKADU/codeops-portfolio/Module04/addis-eats-api-new/internal/validator"
)

func TestValidateImageRejectsTextRenamedAsJPG(t *testing.T) {
	fake := bytes.NewReader([]byte("not really a jpeg file"))
	_, err := ValidateImage(fake)

	var vErr *validator.Error
	if !errors.As(err, &vErr) {
		t.Fatalf("expected *validator.Error, got %v", err)
	}
	if _, ok := vErr.Fields["image"]; !ok {
		t.Errorf("expected error on image field, got %v", vErr.Fields)
	}
}

func TestValidateImageRejectsSVG(t *testing.T) {
	svg := bytes.NewReader([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	_, err := ValidateImage(svg)

	var vErr *validator.Error
	if !errors.As(err, &vErr) {
		t.Fatalf("expected *validator.Error for SVG, got %v", err)
	}
}

func TestValidateImageAcceptsValidPNG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png encode failed: %v", err)
	}

	got, err := ValidateImage(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ContentType != "image/png" {
		t.Errorf("ContentType = %q, want image/png", got.ContentType)
	}
	if len(got.Key) < 10 {
		t.Errorf("expected generated key, got %q", got.Key)
	}
}
