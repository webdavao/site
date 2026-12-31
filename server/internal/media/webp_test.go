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

func TestConvertWebPToPNGRejectsOversizedAndBombInputs(t *testing.T) {
	// Input exceeding MaxWebPInputBytes rejected before decoding.
	oversized := make([]byte, MaxWebPInputBytes+1)
	if _, err := ConvertWebPBytesToPNG(oversized); err == nil {
		t.Fatal("expected error for oversized WebP input")
	}

	// Crafted VP8X header claiming 5000x5000 pixels (exceeds MaxImageDimension / MaxImagePixels).
	bomb := make([]byte, 30)
	copy(bomb[0:4], "RIFF")
	bomb[4] = 22 // file size - 8
	copy(bomb[8:12], "WEBP")
	copy(bomb[12:16], "VP8X")
	bomb[16] = 10 // chunk payload size
	// width - 1 = 4999 (0x001387 LE)
	bomb[24] = 0x87
	bomb[25] = 0x13
	bomb[26] = 0x00
	// height - 1 = 4999 (0x001387 LE)
	bomb[27] = 0x87
	bomb[28] = 0x13
	bomb[29] = 0x00
	if _, err := ConvertWebPBytesToPNG(bomb); err == nil {
		t.Fatal("expected decompression bomb guard to reject 5000x5000 WebP")
	}
}
