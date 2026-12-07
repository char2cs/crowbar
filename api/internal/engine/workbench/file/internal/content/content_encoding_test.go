package content_test

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/content"
)

func TestWrite_DecodesContentByEncoding(t *testing.T) {
	binary := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0xFF, 0xFE, 0x01}
	cases := []struct {
		name     string
		content  string
		encoding string
		want     []byte
	}{
		{name: "empty encoding is utf8", content: "plain", encoding: "", want: []byte("plain")},
		{name: "explicit utf8", content: "plain", encoding: "utf8", want: []byte("plain")},
		{
			name:     "base64 is byte faithful",
			content:  base64.StdEncoding.EncodeToString(binary),
			encoding: "base64",
			want:     binary,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, content.Write(dir, "f", tc.content, tc.encoding))

			got, err := os.ReadFile(filepath.Join(dir, "f"))
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestWrite_RejectsBadEncodingWithoutWriting(t *testing.T) {
	cases := []struct {
		name     string
		content  string
		encoding string
	}{
		{name: "invalid base64", content: "not!valid!base64", encoding: "base64"},
		{name: "unsupported encoding", content: "data", encoding: "rot13"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()

			require.Error(t, content.Write(dir, "f", tc.content, tc.encoding))
			assert.Empty(t, entryNames(t, dir), "no file may be written on an encoding error")
		})
	}
}
