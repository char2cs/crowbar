package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/phase"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

func newStopEnd(
	store *fakeLedger,
	live *lifecycle.RunnerLive,
	ender *fakeStopEnder,
) *lifecycle.StopEnd {
	runner := lifecycle.NewStopRunner(store, fakeStopTurns{}, &fakeStopMoves{}, ender, background.NewBackground())
	return lifecycle.NewStopEnd(
		hold.NewParks(), hold.NewLocks(), phase.NewPhases(fakeSnapshots{}), live,
		lifecycle.NewStopStale(store, live), runner, ender,
	)
}

type stopEndCase struct {
	name        string
	runners     []session.Runner
	rows        []transcript.AliasLedgerRow
	markOK      bool
	retireErr   error
	wantErr     string
	wantRetired []string
}

func (c stopEndCase) run(
	t *testing.T,
) {
	t.Helper()
	store := storeWith(t, c.rows)
	ender := &fakeStopEnder{markOK: c.markOK, retireErr: c.retireErr}
	err := newStopEnd(store, liveWith(t, c.runners), ender).End(context.Background(), "t1", fakeStopInterrupts{})
	requireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantRetired, ender.retired)
	st, err := store.State(context.Background(), "t1")
	require.NoError(t, err)
	require.False(t, st.Busy())
}

func TestStopEndEnd(t *testing.T) {
	runners := []session.Runner{{ID: "r1", CurrentChatID: "t1"}}
	tests := []stopEndCase{
		{name: "live runner is retired as stopped", runners: runners, markOK: true, wantRetired: []string{"r1/stopped"}},
		{name: "runner already ending elsewhere", runners: runners},
		{name: "retire fails", runners: runners, markOK: true, retireErr: errors.New("pty"), wantErr: "pty", wantRetired: []string{"r1/stopped"}},
		{name: "no runner settles the stale work", rows: runningTurnRows(t, "r1")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestStopEndEndWaitsOutARunnerThatIsAlreadyExiting(t *testing.T) {
	live := liveWith(t, []session.Runner{{ID: "r1", CurrentChatID: "t1"}})
	_, ok := live.MarkExiting("r1", exit.Exited)
	require.True(t, ok)
	ender := &fakeStopEnder{markOK: true}
	go live.Remove("r1")
	err := newStopEnd(newFakeLedger(), live, ender).End(context.Background(), "t1", fakeStopInterrupts{})
	require.NoError(t, err)
	require.Empty(t, ender.retired)
}

func TestStopEndEndGivesUpWhenTheCallerLeavesWhileWaiting(t *testing.T) {
	live := liveWith(t, []session.Runner{{ID: "r1", CurrentChatID: "t1"}})
	_, ok := live.MarkExiting("r1", exit.Exited)
	require.True(t, ok)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := newStopEnd(newFakeLedger(), live, &fakeStopEnder{}).End(ctx, "t1", fakeStopInterrupts{})
	require.ErrorIs(t, err, context.Canceled)
}
