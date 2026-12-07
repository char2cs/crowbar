package migration_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration"
)

func TestOpenRealCopy_ClonesTheTree(t *testing.T) {
	source := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(source, "state", "store"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(source, "state", "store", "a.db"), []byte("rows"), 0o600))
	copied, err := migration.OpenRealCopy(t.Context(), source, t.TempDir())
	require.NoError(t, err)
	want, err := migration.StoreChecksums(source)
	require.NoError(t, err)
	got, err := migration.StoreChecksums(copied.Home.Root())
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestOpenRealCopy_RefusesEntriesItCannotCopy(t *testing.T) {
	source := t.TempDir()
	require.NoError(t, os.Symlink(source, filepath.Join(source, "loop")))
	_, err := migration.OpenRealCopy(t.Context(), source, t.TempDir())
	require.ErrorIs(t, err, migration.ErrUnsupportedEntry)
}
