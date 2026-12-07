package fs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMkdir(t *testing.T) {
	fx := newFixture(t)
	require.NoError(t, os.Mkdir(filepath.Join(fx.space, "existing"), 0o755))
	tests := []struct {
		name string
		path string
	}{
		{name: "single", path: filepath.Join(fx.space, "a")},
		{name: "nested", path: filepath.Join(fx.space, "b", "c", "d")},
		{name: "existing", path: filepath.Join(fx.space, "existing")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NoError(t, fx.files.Mkdir(fx.scope, tt.path))
			info, err := os.Stat(tt.path)
			require.NoError(t, err)
			require.True(t, info.IsDir())
		})
	}
}

func TestMkdirRefusals(t *testing.T) {
	fx := newFixture(t)
	require.NoError(t, os.Symlink(fx.home, filepath.Join(fx.space, "link")))
	tests := []struct {
		name string
		path string
	}{
		{name: "outside", path: filepath.Join(fx.home, "e")},
		{name: "through a link out", path: filepath.Join(fx.space, "link", "f")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Error(t, fx.files.Mkdir(fx.scope, tt.path))
		})
	}
	entries, err := os.ReadDir(fx.home)
	require.NoError(t, err)
	require.Empty(t, entries)
}
