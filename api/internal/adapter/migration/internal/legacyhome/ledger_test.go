package legacyhome

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
	ledgerrow "github.com/char2cs/crowbar/api/internal/domain/ledger/row"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func writeLedger(
	t *testing.T,
	path string,
) {
	t.Helper()
	WriteLedgerRows(t, path, ledgerrow.Row{Kind: ledgerrow.KindUserMessage, TurnID: "t1", Body: []byte(`{}`), At: time.Now()})
}

func writeLedgerAt(
	t *testing.T,
	path string,
) {
	t.Helper()
	if path != "" {
		writeLedger(t, path)
	}
}

func TestLedgerRows_Rows(t *testing.T) {
	tests := []struct {
		name  string
		file  func(h homeFiles) string
		chat  string
		count int
	}{
		{"no ledger holds nothing", func(homeFiles) string { return "" }, "c1", 0},
		{"the legacy ledger", func(h homeFiles) string { return h.ledger }, "c1", 1},
		{"the merged agents store once the legacy ledger is gone", func(h homeFiles) string { return h.agents }, "c1", 1},
		{"a chat the ledger does not know", func(h homeFiles) string { return h.ledger }, "c2", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := testutil.FixtureHome(t)
			files := homeFiles{ledger: filepath.Join(h.Store(), ledgerstore.FileName), agents: location.Target(h, location.AgentsFile)}
			writeLedgerAt(t, tt.file(files))

			rows, err := NewRows(h).Rows(t.Context(), tt.chat)

			require.NoError(t, err)
			assert.Len(t, rows, tt.count)
		})
	}
}

type homeFiles struct {
	ledger string
	agents string
}

func WriteLedgerRows(
	t *testing.T,
	path string,
	rows ...ledgerrow.Row,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), location.StoreDirMode))
	db, err := storesqlite.OpenDB(path)
	require.NoError(t, err)
	store, err := ledgerstore.Open(t.Context(), db, time.Now)
	require.NoError(t, err)
	for _, row := range rows {
		_, _, err = store.Append(t.Context(), "c1", row)
		require.NoError(t, err)
	}
	require.NoError(t, location.Close(db))
}
