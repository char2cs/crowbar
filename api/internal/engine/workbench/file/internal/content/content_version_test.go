package content_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/content"
)

func TestUnchanged(
	t *testing.T,
) {
	root := t.TempDir()
	path := filepath.Join(root, "a.txt")
	require.NoError(t, os.WriteFile(path, []byte("one"), 0o600))
	read, err := content.Read(root, "a.txt")
	require.NoError(t, err)
	written, err := content.VersionOf("one", "")
	require.NoError(t, err)

	assert.Equal(t, written, read.Version)
	cases := []struct {
		name string
		path string
		base string
		want error
	}{
		{"the version read", "a.txt", read.Version, nil},
		{"another version", "a.txt", "stale", content.ErrDocumentChanged},
		{"a file that is gone", "b.txt", read.Version, content.ErrDocumentChanged},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.ErrorIs(t, content.Unchanged(root, tc.path, tc.base), tc.want)
		})
	}
	assert.ErrorIs(t, content.UnchangedAbs(path, "stale"), content.ErrDocumentChanged)
}
