package internal

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
)

func legacyViewWith(
	t *testing.T,
	h home.Home,
) (
	path string,
) {
	t.Helper()
	path = filepath.Join(h.State(), legacyViewFile)
	require.NoError(t, os.MkdirAll(h.State(), 0o700))
	db, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	require.NoError(t, db.Exec("CREATE TABLE "+legacyGitTable+" (id TEXT)").Error)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())
	return path
}

func tablePresent(
	t *testing.T,
	path string,
) bool {
	t.Helper()
	db, err := sqlite.OpenDB(path)
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, sqlDB.Close()) })
	return db.Migrator().HasTable(legacyGitTable)
}

func openDropSession(
	t *testing.T,
) (
	h home.Home,
	session migration.DropSession,
) {
	t.Helper()
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	session, err = migrateDrop{}.Open(t.Context(), h)
	require.NoError(t, err)
	return h, session
}

func TestMigrateDrop_DropLegacy_ViewWithLegacyTable(t *testing.T) {
	h, session := openDropSession(t)
	path := legacyViewWith(t, h)

	require.NoError(t, session.DropLegacy(t.Context()))

	assert.False(t, tablePresent(t, path))
	assert.NoError(t, session.Close())
}

func TestMigrateDrop_DropLegacy_ViewDatabaseAbsent(t *testing.T) {
	h, session := openDropSession(t)

	require.NoError(t, session.DropLegacy(t.Context()))

	assert.NoFileExists(t, filepath.Join(h.State(), legacyViewFile))
	assert.NoError(t, session.Close())
}

func checkMigrateDrop_PutOperation(
	t *testing.T,
	built builtStack,
) {
	args, err := importArgs(t.Context(), testEnv(t), built.Layers)
	require.NoError(t, err)
	session, err := args.Drop.Open(t.Context(), built.Adapters.Home())
	require.NoError(t, err)

	require.NoError(t, session.PutOperation(t.Context(), carriedFailure("1c7d2b63-9e20-4d4f-8b88-2a3e4d5c6b72")))

	got, err := built.Repos.OperationReader.Get(t.Context(), "1c7d2b63-9e20-4d4f-8b88-2a3e4d5c6b72")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, operation.Failed, got.State)
}
