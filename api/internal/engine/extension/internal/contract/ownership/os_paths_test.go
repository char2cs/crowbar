package ownership_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/folderport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/ownership"
)

var _ folderport.FoldersPaths = (*ownership.OSPaths)(nil)

func TestOSPathsExists(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "a directory", path: dir, want: true},
		{name: "a file", path: file, want: true},
		{name: "a missing path", path: filepath.Join(dir, "missing"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, ownership.NewOSPaths().Exists(tt.path))
		})
	}
}

func TestOSPathsEvalSymlinks(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	target := filepath.Join(dir, "real")
	require.NoError(t, os.Mkdir(target, 0o700))
	link := filepath.Join(dir, "link")
	require.NoError(t, os.Symlink(target, link))
	tests := []struct {
		name    string
		path    string
		want    string
		wantErr bool
	}{
		{name: "a link resolves to its target", path: link, want: target},
		{name: "a plain path is unchanged", path: target, want: target},
		{name: "a missing path fails", path: filepath.Join(dir, "missing"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ownership.NewOSPaths().EvalSymlinks(tt.path)

			require.Equal(t, tt.wantErr, err != nil)
			require.Equal(t, tt.want, got)
		})
	}
}
