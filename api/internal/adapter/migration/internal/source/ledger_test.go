package source

import (
	"path/filepath"
	"testing"
	"time"

	modelledger "github.com/char2cs/crowbar/api/internal/domain/ledger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/fixture/sourcefix"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/place"
	ledgerstore "github.com/char2cs/crowbar/api/internal/adapter/store/ledger"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func writeLedger(
	t *testing.T,
	path string,
) {
	t.Helper()
	sourcefix.WriteLedgerRows(t, path, modelledger.Row{Kind: modelledger.KindUserMessage, TurnID: "t1", Body: []byte(`{}`), At: time.Now()})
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
			files := homeFiles{ledger: filepath.Join(h.Store(), ledgerstore.FileName), agents: place.Target(h, place.AgentsFile)}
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
