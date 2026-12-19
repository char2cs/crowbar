package legacyworld

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestRead_ReadsTheLedgerOfALegacyHome(t *testing.T) {
	h := testutil.FixtureHome(t)
	store := filepath.Join(h.Root(), "state", "store")
	require.NoError(t, os.MkdirAll(store, 0o700))
	db, err := sql.Open("sqlite", filepath.Join(store, "chat_ledger.db"))
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "CREATE TABLE chat_ledger (chat_id TEXT, seq INTEGER, kind TEXT, turn_id TEXT, scope TEXT, at INTEGER, body BLOB)")
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "INSERT INTO chat_ledger VALUES ('c1', 1, 'user', 't1', 'main', 1000000, x'7b7d')")
	require.NoError(t, err)
	require.NoError(t, db.Close())

	w, err := Read(t.Context(), h)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, w.Close()) })

	rows, err := w.Rows(t.Context(), "c1")
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, int64(1), rows[0].Seq)
	assert.Equal(t, "t1", rows[0].TurnID)
}

func TestRead_RefusesAHomeWithoutAStateDirectory(t *testing.T) {
	_, err := Read(t.Context(), testutil.FixtureHome(t))

	require.Error(t, err)
}
