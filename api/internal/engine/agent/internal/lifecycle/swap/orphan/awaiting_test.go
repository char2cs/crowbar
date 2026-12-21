package orphan_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/swapfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/swap"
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
	live := resumefix.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}})
	store := haltfix.StoreWith(t, pendingPromptRows(t, c.owner))
	watcher := &swapfix.FakeLedgerWatcher{Store: store, Err: c.watchErr, OnWatch: func() { live.Remove("r1") }}
	pending := swap.NewSwitchPending(swap.NewSwitchOrphans(store, live), watcher)
	hold, park := swapfix.NewHold(t)
	waited, err := pending.WaitOut(park, hold, "t1")
	capabilityfix.RequireFailure(t, err, c.wantErr)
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
	live := resumefix.LiveWith(t, nil)
	store := preparefix.NewFakeLedger()
	pending := swap.NewSwitchPending(swap.NewSwitchOrphans(store, live), &swapfix.FakeLedgerWatcher{Store: store})
	hold, park := swapfix.NewHold(t)
	waited, err := pending.WaitOut(park, hold, "t1")
	require.NoError(t, err)
	require.False(t, waited)
}

func TestSwitchPendingWaitOutStopsWhenPreempted(t *testing.T) {
	live := resumefix.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}})
	store := haltfix.StoreWith(t, pendingPromptRows(t, "r1"))
	pending := swap.NewSwitchPending(swap.NewSwitchOrphans(store, live), &swapfix.FakeLedgerWatcher{Store: store})
	hold, _ := swapfix.NewHold(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := pending.WaitOut(ctx, hold, "t1")
	require.ErrorIs(t, err, context.Canceled)
}
