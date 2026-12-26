package system

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPathsResolveFollowsEveryLink(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	real := filepath.Join(base, "real")
	require.NoError(t, os.MkdirAll(filepath.Join(real, "space"), 0o700))
	require.NoError(t, os.Symlink(real, filepath.Join(base, "link")))
	require.NoError(t, os.Symlink(filepath.Join(real, "space"), filepath.Join(base, "shortcut")))

	for _, given := range []string{"link/space", "shortcut", "real/space"} {
		resolved, err := NewPaths().Resolve(filepath.Join(base, given))

		require.NoError(t, err)
		assert.Equal(t, filepath.Join(real, "space"), resolved, given)
	}
	_, err = NewPaths().Resolve(filepath.Join(base, "link", "none"))
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

func TestPaths(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))
	paths := NewPaths()
	tests := map[string]struct {
		path string
		want bool
	}{
		"existing file": {file, true},
		"missing path":  {filepath.Join(dir, "none"), false},
		"existing dir":  {dir, true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := paths.Exists(tc.path)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
	info, err := paths.Stat(file)
	require.NoError(t, err)
	assert.Equal(t, int64(1), info.Size())
}
