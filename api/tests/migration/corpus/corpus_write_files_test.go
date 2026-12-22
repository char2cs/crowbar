package corpus_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/probe"

	"github.com/stretchr/testify/require"
)

func TestHomeCarriesTheLayoutMarker(t *testing.T) {
	t.Parallel()
	home, _ := probe.Small(t)
	data, err := os.ReadFile(filepath.Join(home, "LAYOUT"))
	require.NoError(t, err)
	require.Equal(t, "1\n", string(data))
}

func TestHomeFilesAreOwnerOnly(t *testing.T) {
	t.Parallel()
	home, _ := probe.Small(t)
	err := filepath.WalkDir(home, func(
		path string,
		entry os.DirEntry,
		walkErr error,
	) error {
		if walkErr != nil || path == home {
			return walkErr
		}
		return requireOwnerOnly(t, path, entry)
	})
	require.NoError(t, err)
}

func requireOwnerOnly(
	t *testing.T,
	path string,
	entry os.DirEntry,
) error {
	t.Helper()
	info, err := entry.Info()
	if err != nil {
		return err
	}
	require.Zero(t, info.Mode().Perm()&0o077, path)
	return nil
}
