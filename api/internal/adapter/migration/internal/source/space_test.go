package source_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	sourcepkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/source"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

const projectsDDL = "CREATE TABLE projects (id TEXT PRIMARY KEY, name TEXT, path TEXT, last_activity DATETIME, `order` INTEGER," +
	" avatar_has_icon NUMERIC, avatar_version INTEGER, avatar_emoji TEXT, deleting NUMERIC);" +
	"INSERT INTO projects (id, name, path, `order`, deleting) VALUES ('p1','One','/one',0,0)"

func TestLegacySpaceSource_AHomeWithoutALegacyStoreHoldsNothing(t *testing.T) {
	h := testutil.FixtureHome(t)

	snapshot, err := sourcepkg.NewSpace().Snapshot(t.Context(), h)

	require.NoError(t, err)
	assert.Empty(t, snapshot.Home.Projects)
	assert.NoFileExists(t, viewdb.Path(h))
}

func TestLegacySpaceSource_ReadsTheProjectsOfTheLegacyStore(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.ExecViewDB(t, h, projectsDDL)

	snapshot, err := sourcepkg.NewSpace().Snapshot(t.Context(), h)

	require.NoError(t, err)
	assert.Equal(t, []workspace.Project{{ID: "p1", Name: "One", Path: "/one"}}, snapshot.Home.Projects)
}

func TestLegacySpaceSource_KeepsWhatItReadAfterTheStoreIsGone(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.ExecViewDB(t, h, projectsDDL)
	source := sourcepkg.NewSpace()
	first, err := source.Snapshot(t.Context(), h)
	require.NoError(t, err)
	require.NoError(t, os.Remove(viewdb.Path(h)))

	second, err := source.Snapshot(t.Context(), h)

	require.NoError(t, err)
	assert.Equal(t, first, second)
	assert.NoFileExists(t, viewdb.Path(h))
}
