package lifecycle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func newSwitchGate(
	live *lifecycle.RunnerLive,
	store *fakeLedger,
) *lifecycle.SwitchGate {
	orphans := lifecycle.NewSwitchOrphans(store, live)
	watcher := &fakeLedgerWatcher{store: store, onWatch: func() { live.Remove("r1") }}
	return lifecycle.NewSwitchGate(
		lifecycle.NewSwitchSettled(live), lifecycle.NewStopStale(store, live), store, lifecycle.NewSwitchPending(orphans, watcher),
	)
}

func TestSwitchGateClear(t *testing.T) {
	runner := []session.Runner{{ID: "r1", CurrentChatID: "t1"}}
	tests := []struct {
		name      string
		runners   []session.Runner
		rows      []transcript.AliasLedgerRow
		wantRetry bool
		wantErr   error
	}{
		{name: "idle thread is clear"},
		{name: "work in progress refuses", runners: runner, rows: runningTurnRows(t, "r1"), wantErr: fault.ErrBusy},
		{name: "stale work of a gone runner is settled first", rows: runningTurnRows(t, "ghost")},
		{name: "a pending prompt is waited out and the caller retries", runners: runner, rows: pendingPromptRows(t, "r1"), wantRetry: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			live := liveWith(t, tc.runners)
			hold, park := newHold(t)
			retry, err := newSwitchGate(live, storeWith(t, tc.rows)).Clear(park, hold, "t1")
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.wantRetry, retry)
		})
	}
}
