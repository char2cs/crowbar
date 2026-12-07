package attachment_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
)

func TestContentType_IsSniffedFromTheStoredBytes(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{"png", pngBytes(), "image/png"},
		{"jpeg", []byte("\xff\xd8\xff\xe0\x00\x10JFIF"), "image/jpeg"},
		{"gif", []byte("GIF89a\x01\x00\x01\x00"), "image/gif"},
		{"pdf", []byte("%PDF-1.4\n"), "application/pdf"},
		{"svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`), "image/svg+xml"},
		{"svg after a long prefix is not sniffed", []byte(strings.Repeat("a", 600) + "<svg>"), "text/plain; charset=utf-8"},
		{"plain text", []byte("hello"), "text/plain; charset=utf-8"},
		{"binary", []byte{0x00, 0x01, 0x02, 0x03}, "application/octet-stream"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := attachment.New(dirsIn(t.TempDir()))
			stored, err := svc.Upload(threadID, uploadID, "f", tc.data)
			require.NoError(t, err)
			assert.Equal(t, tc.want, stored.ContentType)
			_, got, err := svc.Get(threadID, stored.FileName)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func fixedNow() string {
	return "42"
}

func TestSyntheticName_UsesTheContentTypeExtension(t *testing.T) {
	tests := []struct {
		contentType string
		want        string
	}{
		{"image/png", "pasted-image-42.png"},
		{"image/jpeg", "pasted-image-42.jpg"},
		{"image/gif", "pasted-image-42.gif"},
		{"image/webp", "pasted-image-42.webp"},
		{"application/pdf", "pasted-image-42.pdf"},
		{"text/plain", "pasted-image-42.bin"},
		{"", "pasted-image-42.bin"},
	}
	for _, tc := range tests {
		t.Run(tc.want, func(t *testing.T) {
			assert.Equal(t, tc.want, attachment.SyntheticName(tc.contentType, fixedNow))
		})
	}
}
