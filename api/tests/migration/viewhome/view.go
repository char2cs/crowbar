package viewhome

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	ownerDirMode os.FileMode = 0o700
)

func ExecViewDB(
	t *testing.T,
	h home.Home,
	sql string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(h.State(), ownerDirMode))
	db, err := storesqlite.OpenDB(location.ViewPath(h))
	require.NoError(t, err)
	require.NoError(t, db.Exec(sql).Error)
	require.NoError(t, location.Close(db))
}

func StoreDir(
	t *testing.T,
	h home.Home,
) string {
	t.Helper()
	require.NoError(t, os.MkdirAll(h.Store(), ownerDirMode))
	return h.Store()
}
