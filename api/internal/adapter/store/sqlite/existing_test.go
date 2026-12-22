package sqlite_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestOpenExistingDB_OpensOnlyWhatIsThere(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.ExecViewDB(t, h, "CREATE TABLE t (id TEXT)")

	present, presentErr := sqlite.OpenExisting(location.ViewPath(h))
	absentPath := filepath.Join(h.State(), "absent.db")
	absent, absentErr := sqlite.OpenExisting(absentPath)

	require.NoError(t, presentErr)
	require.NoError(t, absentErr)
	require.NotNil(t, present)
	assert.Nil(t, absent)
	assert.NoFileExists(t, absentPath)
	require.NoError(t, location.CloseExisting(present))
	require.NoError(t, location.CloseExisting(absent))
}
