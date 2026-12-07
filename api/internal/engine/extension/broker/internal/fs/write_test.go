package fs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWriteCreates(t *testing.T) {
	fx := newFixture(t)
	path := filepath.Join(fx.space, "file.txt")
	require.NoError(t, fx.files.Write(fx.scope, path, []byte("new")))
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "new", string(got))
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o644), info.Mode().Perm())
}

func TestWriteReplaces(t *testing.T) {
	tests := []struct {
		name string
		mode os.FileMode
		data string
	}{
		{name: "keeps a private mode", mode: 0o600, data: "new"},
		{name: "keeps a shared mode", mode: 0o664, data: "new"},
		{name: "replaces with empty", mode: 0o644, data: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fx := newFixture(t)
			path := writeSpaceFile(t, fx, "file.txt", "old content")
			require.NoError(t, os.Chmod(path, tt.mode))
			require.NoError(t, fx.files.Write(fx.scope, path, []byte(tt.data)))
			got, err := os.ReadFile(path)
			require.NoError(t, err)
			require.Equal(t, tt.data, string(got))
			info, err := os.Stat(path)
			require.NoError(t, err)
			require.Equal(t, tt.mode, info.Mode().Perm())
			entries, err := os.ReadDir(fx.space)
			require.NoError(t, err)
			require.Len(t, entries, 1)
		})
	}
}

func TestWriteRefusals(t *testing.T) {
	fx := newFixture(t)
	secretDir := filepath.Join(fx.home, ".ssh")
	require.NoError(t, os.MkdirAll(secretDir, 0o755))
	require.NoError(t, os.Symlink(secretDir, filepath.Join(fx.space, "dir-link")))
	tests := []struct {
		name string
		path string
	}{
		{name: "missing parent", path: filepath.Join(fx.space, "absent", "file")},
		{name: "through a link out of the root", path: filepath.Join(fx.space, "dir-link", "id")},
		{name: "outside the roots", path: filepath.Join(fx.home, "file")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Error(t, fx.files.Write(fx.scope, tt.path, []byte("x")))
		})
	}
	entries, err := os.ReadDir(secretDir)
	require.NoError(t, err)
	require.Empty(t, entries)
}
