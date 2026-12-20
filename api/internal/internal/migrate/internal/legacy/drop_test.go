package legacy

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter"
	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/importer"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/domain/operation"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/internal/data"
	"github.com/char2cs/crowbar/api/internal/internal/stack"
	"github.com/char2cs/crowbar/api/internal/internal/system"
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
	session, err = Drop{}.Open(t.Context(), h)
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

func TestDrop_PutOperation(t *testing.T) {
	h, err := home.At(t.TempDir())
	require.NoError(t, err)
	opened, err := stack.Open(t.Context(), stack.Env{Home: h, Clock: system.NewClock()}, []stack.Step{
		{Name: "adapter", Open: stack.Plain(data.OpenAdapter)},
		{Name: "repositories", Open: data.OpenRepositories},
	})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, opened.Close(context.Background())) })
	built := opened.Layers
	operations, err := importer.New(t.Context(), built.Adapters.Store(adapter.Operation))
	require.NoError(t, err)
	session, err := Drop{Operations: operations}.Open(t.Context(), h)
	require.NoError(t, err)
	id := "1c7d2b63-9e20-4d4f-8b88-2a3e4d5c6b72"

	require.NoError(t, session.PutOperation(t.Context(), operation.Operation{
		ID: id, Kind: operation.ThreadCreate, Label: "Importing", Space: "imported-space", State: operation.Failed,
		Items:   []operation.Item{{ID: "a", Label: "A", State: operation.Failed}},
		Error:   &problem.Problem{Code: problem.Internal, Message: "boom"},
		Attempt: 1, CreatedAt: time.Unix(1, 0).UTC(), UpdatedAt: time.Unix(1, 0).UTC(),
	}))

	got, err := built.Repos.OperationReader.Get(t.Context(), id)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, operation.Failed, got.State)
}
