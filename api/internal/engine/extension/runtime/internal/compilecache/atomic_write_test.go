package compilecache

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWriteAtomic(t *testing.T) {
	tests := []struct {
		name     string
		existing []byte
		data     []byte
	}{
		{name: "new file", data: []byte("fresh")},
		{name: "replaces file", existing: []byte("old"), data: []byte("new")},
		{name: "empty data", existing: []byte("old"), data: []byte{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := seed(t, dir, tt.existing)

			require.NoError(t, writeAtomic(path, tt.data))

			got, err := os.ReadFile(path)
			require.NoError(t, err)
			require.Equal(t, tt.data, got)
			entries, err := os.ReadDir(dir)
			require.NoError(t, err)
			require.Len(t, entries, 1)
		})
	}
}

func seed(
	t *testing.T,
	dir string,
	existing []byte,
) string {
	t.Helper()
	path := filepath.Join(dir, "entry")
	if existing != nil {
		require.NoError(t, os.WriteFile(path, existing, 0o600))
	}
	return path
}

func TestWriteAtomicMissingDirFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "absent", "entry")

	require.Error(t, writeAtomic(path, []byte("x")))
}
