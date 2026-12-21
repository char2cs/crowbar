package settle_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/settle"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/require"
)

func TestStopStaleSettle(t *testing.T) {
	tests := []struct {
		name     string
		runners  []model.Runner
		Rows     []ledger.Row
		wantBusy bool
	}{
		{name: "a live runner owns the work", runners: []model.Runner{{ID: "r1", CurrentChatID: "t1"}}, Rows: settle.RunningTurnRows(t, "r1"), wantBusy: true},
		{name: "work with no runner is ended", Rows: settle.RunningTurnRows(t, "r1")},
		{name: "idle thread untouched"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := settle.StoreWith(t, tc.Rows)
			err := settle.NewStopStale(store, settle.LiveWith(t, tc.runners)).Settle(context.Background(), "t1")
			require.NoError(t, err)
			st, err := store.State(context.Background(), "t1")
			require.NoError(t, err)
			require.Equal(t, tc.wantBusy, st.Busy())
		})
	}
}
