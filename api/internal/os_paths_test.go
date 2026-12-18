package internal

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOSPaths(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))
	paths := newOSPaths()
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
