package viewdb_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestOpenExistingDB_OpensOnlyWhatIsThere(t *testing.T) {
	h := testutil.FixtureHome(t)
	fixture.ExecViewDB(t, h, "CREATE TABLE t (id TEXT)")

	present, presentErr := viewdb.OpenExisting(viewdb.Path(h))
	absentPath := filepath.Join(h.State(), "absent.db")
	absent, absentErr := viewdb.OpenExisting(absentPath)

	require.NoError(t, presentErr)
	require.NoError(t, absentErr)
	require.NotNil(t, present)
	assert.Nil(t, absent)
	assert.NoFileExists(t, absentPath)
	require.NoError(t, viewdb.CloseExisting(present))
	require.NoError(t, viewdb.CloseExisting(absent))
}
