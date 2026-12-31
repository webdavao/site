package media

import (
	"bytes"
	"fmt"
	"image/png"
	"io"
	"path"
	"strings"

	"golang.org/x/image/webp"
)

const (
	// MaxWebPInputBytes caps raw WebP bytes accepted for in-process conversion (10 MiB).
	MaxWebPInputBytes = 10 * 1024 * 1024
	// MaxImageDimension caps decoded image width or height to guard against decompression bombs.
	MaxImageDimension = 4096
	// MaxImagePixels caps total decoded pixel count (16 MP).
	MaxImagePixels = 16_000_000
)

// IsWebP reports whether filename has a .webp extension (case-insensitive).
func IsWebP(filename string) bool {
	return strings.EqualFold(path.Ext(strings.TrimSpace(filename)), ".webp")
}

// IsEmailSafeExt reports whether filename uses an image format widely supported by email clients.
func IsEmailSafeExt(filename string) bool {
	switch strings.ToLower(path.Ext(strings.TrimSpace(filename))) {
	case ".png", ".jpg", ".jpeg", ".gif":
		return true
	default:
		return false
	}
}

// ConvertWebPToPNG decodes a WebP image stream and re-encodes it as a PNG using pure Go
// (no CGO required), enforcing input byte and decoded dimension limits against bombs.
func ConvertWebPToPNG(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxWebPInputBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read webp: %w", err)
	}
	if len(data) > MaxWebPInputBytes {
		return nil, fmt.Errorf("webp exceeds %d byte limit", MaxWebPInputBytes)
	}
	cfg, err := webp.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode webp config: %w", err)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, fmt.Errorf("invalid webp dimensions: %dx%d", cfg.Width, cfg.Height)
	}
	if cfg.Width > MaxImageDimension || cfg.Height > MaxImageDimension || int64(cfg.Width)*int64(cfg.Height) > MaxImagePixels {
		return nil, fmt.Errorf("webp dimensions %dx%d exceed safety limits", cfg.Width, cfg.Height)
	}
	img, err := webp.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode webp: %w", err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("encode png: %w", err)
	}
	return buf.Bytes(), nil
}

// ConvertWebPBytesToPNG decodes WebP bytes and returns email-safe PNG bytes.
func ConvertWebPBytesToPNG(data []byte) ([]byte, error) {
	return ConvertWebPToPNG(bytes.NewReader(data))
}
