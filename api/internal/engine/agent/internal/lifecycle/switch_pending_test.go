package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type fakeLedgerWatcher struct {
	store   *fakeLedger
	onWatch func()
	err     error
}

func (w *fakeLedgerWatcher) Read(
	_ context.Context,
	_ string,
	_ int64,
	_ int,
) (
	[]ledger.Row,
	error,
) {
	return nil, nil
}

func (w *fakeLedgerWatcher) View(
	ctx context.Context,
	threadID string,
	fn func(ledger.State) error,
) error {
	st, err := w.store.State(ctx, threadID)
	if err != nil {
		return err
	}
	return fn(st)
}

func (w *fakeLedgerWatcher) Watch(
	ctx context.Context,
	threadID string,
) (
	st ledger.State,
	changed <-chan struct{},
	err error,
) {
	if w.err != nil {
		return ledger.State{}, nil, w.err
	}
	if w.onWatch != nil {
		w.onWatch()
	}
	signal := make(chan struct{})
	close(signal)
	st, err = w.store.State(ctx, threadID)
	return st, signal, err
}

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
	live := liveWith(t, []session.Runner{{ID: "r1", CurrentChatID: "t1"}})
	store := storeWith(t, pendingPromptRows(t, c.owner))
	watcher := &fakeLedgerWatcher{store: store, err: c.watchErr, onWatch: func() { live.Remove("r1") }}
	pending := lifecycle.NewSwitchPending(lifecycle.NewSwitchOrphans(store, live), watcher)
	hold, park := newHold(t)
	waited, err := pending.WaitOut(park, hold, "t1")
	requireFailure(t, err, c.wantErr)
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
	live := liveWith(t, nil)
	store := newFakeLedger()
	pending := lifecycle.NewSwitchPending(lifecycle.NewSwitchOrphans(store, live), &fakeLedgerWatcher{store: store})
	hold, park := newHold(t)
	waited, err := pending.WaitOut(park, hold, "t1")
	require.NoError(t, err)
	require.False(t, waited)
}

func TestSwitchPendingWaitOutStopsWhenPreempted(t *testing.T) {
	live := liveWith(t, []session.Runner{{ID: "r1", CurrentChatID: "t1"}})
	store := storeWith(t, pendingPromptRows(t, "r1"))
	pending := lifecycle.NewSwitchPending(lifecycle.NewSwitchOrphans(store, live), &fakeLedgerWatcher{store: store})
	hold, _ := newHold(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := pending.WaitOut(ctx, hold, "t1")
	require.ErrorIs(t, err, context.Canceled)
}
