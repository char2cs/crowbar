package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func runningTurnRows(
	t *testing.T,
	runnerID string,
) []ledger.Row {
	t.Helper()
	row, err := ledger.NewRow(ledger.KindTurnStarted, "T1", "", ledger.TurnStarted{RunnerID: runnerID})
	require.NoError(t, err)
	return []ledger.Row{row}
}

func storeWith(
	t *testing.T,
	rows []ledger.Row,
) *fakeLedger {
	t.Helper()
	store := newFakeLedger()
	if len(rows) == 0 {
		return store
	}
	_, _, err := store.Append(context.Background(), "t1", rows...)
	require.NoError(t, err)
	return store
}

func TestStopStaleSettle(t *testing.T) {
	tests := []struct {
		name     string
		runners  []model.Runner
		rows     []ledger.Row
		wantBusy bool
	}{
		{name: "a live runner owns the work", runners: []model.Runner{{ID: "r1", CurrentChatID: "t1"}}, rows: runningTurnRows(t, "r1"), wantBusy: true},
		{name: "work with no runner is ended", rows: runningTurnRows(t, "r1")},
		{name: "idle thread untouched"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := storeWith(t, tc.rows)
			err := lifecycle.NewStopStale(store, liveWith(t, tc.runners)).Settle(context.Background(), "t1")
			require.NoError(t, err)
			st, err := store.State(context.Background(), "t1")
			require.NoError(t, err)
			require.Equal(t, tc.wantBusy, st.Busy())
		})
	}
}
