package migration

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestViewDBPath(t *testing.T) {
	h := testutil.FixtureHome(t)

	assert.Equal(t, filepath.Join(h.State(), viewDBFile), viewDBPath(h))
}

func TestCloseDB(t *testing.T) {
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), viewDBFile))
	require.NoError(t, err)

	require.NoError(t, closeDB(db))
}
