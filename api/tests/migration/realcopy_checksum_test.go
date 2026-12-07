package migration_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration"
)

func TestStoreChecksums(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "state"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(root, "LAYOUT"), []byte("1\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "state", "view.db"), []byte("rows"), 0o600))
	before, err := migration.StoreChecksums(root)
	require.NoError(t, err)
	require.Len(t, before, 2)
	again, err := migration.StoreChecksums(root)
	require.NoError(t, err)
	require.Equal(t, before, again)
	require.NoError(t, os.WriteFile(filepath.Join(root, "state", "view.db"), []byte("changed"), 0o600))
	changed, err := migration.StoreChecksums(root)
	require.NoError(t, err)
	require.NotEqual(t, before, changed)
}

func TestStoreChecksums_MissingRoot(t *testing.T) {
	_, err := migration.StoreChecksums(filepath.Join(t.TempDir(), "absent"))
	require.Error(t, err)
}
