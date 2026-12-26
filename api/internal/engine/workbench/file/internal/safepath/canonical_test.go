package safepath_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
)

func TestCanonical_ResolvesSymlinkedParentOfNewFile(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(dir, link))
	want := filepath.Join(safepath.Canonical(dir), "new", "file.md")

	cases := []struct {
		name string
		path string
	}{
		{name: "through symlinked parent", path: filepath.Join(link, "new", "file.md")},
		{name: "with dot-dot segment", path: filepath.Join(dir, "new", "..", "new", "file.md")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, want, safepath.Canonical(tc.path))
		})
	}
}
