package media

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"testing"
)

// 1x1 lossless WebP (RGBA) generated as a minimal valid VP8L image.
const tinyWebPBase64 = "UklGRh4AAABXRUJQVlA4TBEAAAAvAAAAAAfQ//73v/+BiOh/AAA="

func TestWebPHelpers(t *testing.T) {
	if !IsWebP("poster.webp") || !IsWebP("POSTER.WEBP") {
		t.Fatal("expected IsWebP to match .webp case-insensitively")
	}
	if IsWebP("poster.png") {
		t.Fatal("expected IsWebP to return false for .png")
	}
	for _, f := range []string{"a.png", "a.jpg", "a.JPEG", "a.gif"} {
		if !IsEmailSafeExt(f) {
			t.Errorf("expected IsEmailSafeExt(%q) = true", f)
		}
	}
	for _, f := range []string{"a.webp", "a.svg", "a.avif"} {
		if IsEmailSafeExt(f) {
			t.Errorf("expected IsEmailSafeExt(%q) = false", f)
		}
	}
}

func TestConvertWebPBytesToPNG(t *testing.T) {
	rawWebP, err := base64.StdEncoding.DecodeString(tinyWebPBase64)
	if err != nil {
		t.Fatalf("decode base64 fixture: %v", err)
	}

	pngBytes, err := ConvertWebPBytesToPNG(rawWebP)
	if err != nil {
		t.Fatalf("ConvertWebPBytesToPNG failed: %v", err)
	}

	img, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		t.Fatalf("output is not valid PNG: %v", err)
	}
	if bounds := img.Bounds(); bounds.Dx() != 1 || bounds.Dy() != 1 {
		t.Fatalf("decoded PNG size = %dx%d, want 1x1", bounds.Dx(), bounds.Dy())
	}

	if _, err := ConvertWebPBytesToPNG([]byte("not a webp")); err == nil {
		t.Fatal("expected error for invalid WebP input")
	}
}
