package sourcefix

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/viewdb"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
)

func WriteLedgerRows(
	t *testing.T,
	path string,
	rows ...ledgerrow.Row,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), place.StoreDirMode))
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	store, err := ledgerstore.Open(t.Context(), db, time.Now)
	require.NoError(t, err)
	for _, row := range rows {
		_, _, err = store.Append(t.Context(), "c1", row)
		require.NoError(t, err)
	}
	require.NoError(t, viewdb.Close(db))
}
