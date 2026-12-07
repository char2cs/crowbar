package migration_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/migration"
)

func TestRealCopy_MigrateNeverWritesTheSource(t *testing.T) {
	source := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(source, "state"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(source, "state", "marker"), []byte("kept"), 0o600))
	before, err := migration.StoreChecksums(source)
	require.NoError(t, err)
	copied, err := migration.OpenRealCopy(t.Context(), source, t.TempDir())
	require.NoError(t, err)
	require.NoError(t, copied.Migrate(t.Context(), "v-test"))
	after, err := migration.StoreChecksums(source)
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.FileExists(t, copied.Home.LayoutFile())
	require.NoFileExists(t, filepath.Join(source, "LAYOUT"))
}
