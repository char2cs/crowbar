package migration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCopyTree(t *testing.T) {
	tests := []struct {
		name   string
		taken  map[string]string
		copied int64
		want   map[string]string
	}{
		{
			name:   "copies nested files and leaves the source",
			copied: 2,
			want:   map[string]string{"a.txt": "a", "sub/b.txt": "b"},
		},
		{
			name:   "keeps a file whose name is taken",
			taken:  map[string]string{"a.txt": "newer"},
			copied: 1,
			want:   map[string]string{"a.txt": "newer", "sub/b.txt": "b"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			from, to := filepath.Join(root, "from"), filepath.Join(root, "to")
			writeTree(t, from, map[string]string{"a.txt": "a", "sub/b.txt": "b"})
			writeTree(t, to, tc.taken)

			copied, err := copyTree(from, to)

			require.NoError(t, err)
			assert.Equal(t, tc.copied, copied)
			requireTree(t, to, tc.want)
			assert.FileExists(t, filepath.Join(from, "a.txt"))
			assert.NoFileExists(t, filepath.Join(to, "a.txt"+partialName))
		})
	}
}

func TestCopyTree_ReportsAMissingSource(t *testing.T) {
	_, err := copyTree(filepath.Join(t.TempDir(), "absent"), t.TempDir())

	require.ErrorIs(t, err, os.ErrNotExist)
}

func writeTree(
	t *testing.T,
	root string,
	files map[string]string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(root, 0o700))
	for rel, content := range files {
		path := filepath.Join(root, rel)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
		require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	}
}

func requireTree(
	t *testing.T,
	root string,
	want map[string]string,
) {
	t.Helper()
	for rel, content := range want {
		got, err := os.ReadFile(filepath.Join(root, rel))
		require.NoError(t, err)
		assert.Equal(t, content, string(got), rel)
	}
}
