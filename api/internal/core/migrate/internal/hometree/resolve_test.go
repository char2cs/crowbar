package hometree

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveRoot(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	real := filepath.Join(base, "real")
	require.NoError(t, os.Mkdir(real, 0o700))
	link := filepath.Join(base, "link")
	require.NoError(t, os.Symlink(real, link))
	dangling := filepath.Join(base, "dangling")
	require.NoError(t, os.Symlink(filepath.Join(base, "gone"), dangling))

	tests := []struct {
		name      string
		dir       string
		wantRoot  string
		wantFound bool
		wantErr   bool
	}{
		{name: "a directory", dir: real, wantRoot: real, wantFound: true},
		{name: "a symlink to a directory", dir: link, wantRoot: real, wantFound: true},
		{name: "a missing path", dir: filepath.Join(base, "missing"), wantRoot: filepath.Join(base, "missing")},
		{name: "a dangling symlink", dir: dangling, wantRoot: dangling, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root, found, err := ResolveRoot(tc.dir)

			assert.Equal(t, tc.wantRoot, root)
			assert.Equal(t, tc.wantFound, found)
			assert.Equal(t, tc.wantErr, err != nil)
		})
	}
}
