package sqlite_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
)

func TestOpenDB_FilesAreOwnerOnly(t *testing.T) {
	dir := t.TempDir()
	fresh := filepath.Join(dir, "fresh.db")
	loose := filepath.Join(dir, "loose.db")
	for _, p := range []string{loose, loose + "-wal", loose + "-shm"} {
		require.NoError(t, os.WriteFile(p, nil, 0o600))
		require.NoError(t, os.Chmod(p, 0o644))
	}
	for _, path := range []string{fresh, loose} {
		s, err := sqlite.New[project, string](path)
		require.NoError(t, err)
		require.NoError(t, s.Save(context.Background(), project{ID: "p1", Name: "Alpha"}))
		for _, p := range []string{path, path + "-wal", path + "-shm"} {
			info, err := os.Stat(p)
			require.NoError(t, err)
			assert.Equal(t, os.FileMode(0o600), info.Mode().Perm(), p)
		}
	}
}

func TestOwnerOnly_SkipsPathsThatAreNotFiles(t *testing.T) {
	for _, path := range []string{"", ":memory:", "file:x?mode=memory"} {
		require.NoError(t, sqlite.OwnerOnly(path), path)
	}
}
