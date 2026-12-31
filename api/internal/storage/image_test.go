package storage

import (
	"bytes"
	"errors"
	"planet/internal/errcode"
	"testing"
)

func TestReadImage(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n")
	tests := []struct {
		name    string
		data    []byte
		ext     string
		wantErr error
	}{
		{"png", png, ".png", nil},
		{"jpeg", []byte("\xff\xd8\xff\xe0"), ".jpg", nil},
		{"gif", []byte("GIF89a"), ".gif", nil},
		{"webp", []byte("RIFF\x00\x00\x00\x00WEBPVP8 "), ".webp", nil},
		{"html", []byte("<html><script>alert(1)</script>"), "", errcode.ImageType},
		{"svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`), "", errcode.ImageType},
		{"empty", nil, "", errcode.ImageType},
		{"max size", append(bytes.Clone(png), make([]byte, MaxProfileImageSize-len(png))...), ".png", nil},
		{"too large", append(bytes.Clone(png), make([]byte, MaxProfileImageSize)...), "", errcode.ImageTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := ReadImage(bytes.NewReader(tt.data))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err == nil && img.Ext != tt.ext {
				t.Fatalf("ext = %q, want %q", img.Ext, tt.ext)
			}
		})
	}
}
