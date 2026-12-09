package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

func compactionRow(
	t *testing.T,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMarker, "", "", ledger.Marker{Kind: ledger.MarkerCompactionStarted, ProviderTurnID: "pt-1"})
	require.NoError(t, err)
	return row
}

func TestReconcileCompactionsEnd(t *testing.T) {
	tests := []struct {
		name     string
		sweep    fakeSweep
		rows     []ledger.Row
		wantOpen bool
		wantErr  string
	}{
		{name: "a compaction left open is ended", sweep: fakeSweep{compacting: []string{"t1"}}, rows: []ledger.Row{compactionRow(t)}},
		{name: "no compaction ends nothing", sweep: fakeSweep{}, rows: []ledger.Row{compactionRow(t)}, wantOpen: true},
		{name: "a failed sweep is reported", sweep: fakeSweep{err: errors.New("down")}, wantErr: "down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := storeWith(t, tc.rows)
			err := lifecycle.NewReconcileCompactions(tc.sweep, store).End(context.Background())
			requireFailure(t, err, tc.wantErr)
			st, err := store.State(context.Background(), "t1")
			require.NoError(t, err)
			open, _ := st.Compaction()
			require.Equal(t, tc.wantOpen, open)
		})
	}
}
