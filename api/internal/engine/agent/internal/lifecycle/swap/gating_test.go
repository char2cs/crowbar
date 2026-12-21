package swap_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/swapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap"
)

func newSwitchGate(
	live table.Table[runlive.RunnerExit],
	store *preparefix.FakeLedger,
) swap.SwitchGate {
	orphans := swap.NewSwitchOrphans(store, live)
	watcher := &swapfix.FakeLedgerWatcher{Store: store, OnWatch: func() { live.Remove("r1") }}
	return swap.NewSwitchGate(
		swap.NewSwitchSettled(live), halt.NewStopStale(store, live), store, swap.NewSwitchPending(orphans, watcher),
	)
}

func TestSwitchGateClear(t *testing.T) {
	runner := []model.Runner{{ID: "r1", CurrentChatID: "t1"}}
	tests := []struct {
		name      string
		runners   []model.Runner
		Rows      []ledger.Row
		wantRetry bool
		wantErr   error
	}{
		{name: "idle thread is clear"},
		{name: "work in progress refuses", runners: runner, Rows: haltfix.RunningTurnRows(t, "r1"), wantErr: record.ErrBusy},
		{name: "stale work of a gone runner is settled first", Rows: haltfix.RunningTurnRows(t, "ghost")},
		{name: "a pending prompt is waited out and the caller retries", runners: runner, Rows: pendingPromptRows(t, "r1"), wantRetry: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			live := resumefix.LiveWith(t, tc.runners)
			hold, park := swapfix.NewHold(t)
			retry, err := newSwitchGate(live, haltfix.StoreWith(t, tc.Rows)).Clear(park, hold, "t1")
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.wantRetry, retry)
		})
	}
}
