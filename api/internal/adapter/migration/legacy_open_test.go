package migration

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestOpenExistingDB_OpensOnlyWhatIsThere(t *testing.T) {
	h := testutil.FixtureHome(t)
	execViewDB(t, h, "CREATE TABLE t (id TEXT)")

	present, presentErr := openExistingDB(viewDBPath(h))
	absentPath := filepath.Join(h.State(), "absent.db")
	absent, absentErr := openExistingDB(absentPath)

	require.NoError(t, presentErr)
	require.NoError(t, absentErr)
	require.NotNil(t, present)
	assert.Nil(t, absent)
	assert.NoFileExists(t, absentPath)
	require.NoError(t, closeExistingDB(present))
	require.NoError(t, closeExistingDB(absent))
}
