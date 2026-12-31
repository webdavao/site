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
// (no CGO required).
func ConvertWebPToPNG(r io.Reader) ([]byte, error) {
	img, err := webp.Decode(r)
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
