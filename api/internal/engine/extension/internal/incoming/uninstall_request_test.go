package incoming_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/incoming"
)

func TestIsUninstallRequest(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{path: "/h/incoming/uninstall-quill.json", want: true},
		{path: "/h/incoming/quill-1.0.0.crowbar-ext"},
		{path: "/h/incoming/uninstall-quill.txt"},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			require.Equal(t, tc.want, incoming.IsUninstallRequest(tc.path))
		})
	}
}

type readCase struct {
	name    string
	content string
	want    incoming.UninstallRequest
	fails   bool
}

func TestReadUninstallRequest(t *testing.T) {
	tests := []readCase{
		{name: "a request", content: `{"id":"quill","version":"1.0.0","digest":"abc"}`, want: incoming.UninstallRequest{ID: "quill", Version: "1.0.0", Digest: "abc"}},
		{name: "not json", content: `nope`, fails: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c readCase) check(t *testing.T) {
	path := filepath.Join(t.TempDir(), "uninstall-quill.json")
	require.NoError(t, os.WriteFile(path, []byte(c.content), 0o600))

	got, err := incoming.ReadUninstallRequest(path)

	if c.fails {
		require.Error(t, err)
		return
	}
	require.NoError(t, err)
	require.Equal(t, c.want, got)
}

func TestReadUninstallRequestOfAMissingFile(t *testing.T) {
	_, err := incoming.ReadUninstallRequest(filepath.Join(t.TempDir(), "uninstall-quill.json"))

	require.ErrorIs(t, err, os.ErrNotExist)
}
