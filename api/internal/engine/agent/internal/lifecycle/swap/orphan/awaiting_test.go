package orphan_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap/orphan"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"
)

type switchPendingCase struct {
	name      string
	owner     string
	watchErr  error
	wantWaits bool
	wantErr   string
}

func (c switchPendingCase) run(
	t *testing.T,
) {
	t.Helper()
	live := orphan.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}})
	store := orphan.StoreWith(t, orphan.PendingPromptRows(t, c.owner))
	watcher := &orphan.FakeLedgerWatcher{Store: store, Err: c.watchErr, OnWatch: func() { live.Remove("r1") }}
	pending := orphan.NewSwitchPending(orphan.NewSwitchOrphans(store, live), watcher)
	hold, park := orphan.NewHold(t)
	waited, err := pending.WaitOut(park, hold, "t1")
	orphan.RequireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantWaits, waited)
}

func TestSwitchPendingWaitOut(t *testing.T) {
	tests := []switchPendingCase{
		{name: "a prompt of a gone runner is settled, not waited for", owner: "ghost"},
		{name: "a live runner's prompt is waited out", owner: "r1", wantWaits: true},
		{name: "watching the ledger fails", owner: "r1", watchErr: errors.New("db"), wantWaits: true, wantErr: "watch ledger"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestSwitchPendingWaitOutWithNothingPending(t *testing.T) {
	live := orphan.LiveWith(t, nil)
	store := orphan.NewFakeLedger()
	pending := orphan.NewSwitchPending(orphan.NewSwitchOrphans(store, live), &orphan.FakeLedgerWatcher{Store: store})
	hold, park := orphan.NewHold(t)
	waited, err := pending.WaitOut(park, hold, "t1")
	require.NoError(t, err)
	require.False(t, waited)
}

func TestSwitchPendingWaitOutStopsWhenPreempted(t *testing.T) {
	live := orphan.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}})
	store := orphan.StoreWith(t, orphan.PendingPromptRows(t, "r1"))
	pending := orphan.NewSwitchPending(orphan.NewSwitchOrphans(store, live), &orphan.FakeLedgerWatcher{Store: store})
	hold, _ := orphan.NewHold(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := pending.WaitOut(ctx, hold, "t1")
	require.ErrorIs(t, err, context.Canceled)
}
