package reconcile_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/session"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/waitfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile"
)

func compactionRow(
	t *testing.T,
) ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindMarker, "", "", session.Marker{Kind: session.MarkerCompactionStarted, ProviderTurnID: "pt-1"})
	require.NoError(t, err)
	return row
}

func TestReconcileCompactionsEnd(t *testing.T) {
	tests := []struct {
		name     string
		sweep    waitfix.FakeSweep
		Rows     []ledger.Row
		wantOpen bool
		wantErr  string
	}{
		{name: "a compaction left open is ended", sweep: waitfix.FakeSweep{Compacting: []string{"t1"}}, Rows: []ledger.Row{compactionRow(t)}},
		{name: "no compaction ends nothing", sweep: waitfix.FakeSweep{}, Rows: []ledger.Row{compactionRow(t)}, wantOpen: true},
		{name: "a failed sweep is reported", sweep: waitfix.FakeSweep{Err: errors.New("down")}, wantErr: "down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := haltfix.StoreWith(t, tc.Rows)
			err := reconcile.NewCompactions(tc.sweep, store).End(context.Background())
			capabilityfix.RequireFailure(t, err, tc.wantErr)
			st, err := store.State(context.Background(), "t1")
			require.NoError(t, err)
			open, _ := st.Compaction()
			require.Equal(t, tc.wantOpen, open)
		})
	}
}
