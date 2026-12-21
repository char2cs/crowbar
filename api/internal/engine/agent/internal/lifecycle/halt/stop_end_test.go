package halt_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
)

type stopEndCase struct {
	name        string
	runners     []model.Runner
	Rows        []ledger.Row
	MarkOK      bool
	RetireErr   error
	wantErr     string
	wantRetired []string
}

func (c stopEndCase) run(
	t *testing.T,
) {
	t.Helper()
	store := haltfix.StoreWith(t, c.Rows)
	ender := &haltfix.FakeStopEnder{MarkOK: c.MarkOK, RetireErr: c.RetireErr}
	err := haltfix.NewStopEnd(store, resumefix.LiveWith(t, c.runners), ender).End(context.Background(), "t1", fakeStopInterrupts{})
	capabilityfix.RequireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantRetired, ender.Retired)
	st, err := store.State(context.Background(), "t1")
	require.NoError(t, err)
	require.False(t, st.Busy())
}

func TestStopEndEnd(t *testing.T) {
	runners := []model.Runner{{ID: "r1", CurrentChatID: "t1"}}
	tests := []stopEndCase{
		{name: "live runner is retired as stopped", runners: runners, MarkOK: true, wantRetired: []string{"r1/stopped"}},
		{name: "runner already ending elsewhere", runners: runners},
		{name: "retire fails", runners: runners, MarkOK: true, RetireErr: errors.New("pty"), wantErr: "pty", wantRetired: []string{"r1/stopped"}},
		{name: "no runner settles the stale work", Rows: haltfix.RunningTurnRows(t, "r1")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func TestStopEndEndWaitsOutARunnerThatIsAlreadyExiting(t *testing.T) {
	live := resumefix.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}})
	_, ok := live.MarkExiting("r1", model.AgentExitExited)
	require.True(t, ok)
	ender := &haltfix.FakeStopEnder{MarkOK: true}
	go live.Remove("r1")
	err := haltfix.NewStopEnd(preparefix.NewFakeLedger(), live, ender).End(context.Background(), "t1", fakeStopInterrupts{})
	require.NoError(t, err)
	require.Empty(t, ender.Retired)
}

func TestStopEndEndGivesUpWhenTheCallerLeavesWhileWaiting(t *testing.T) {
	live := resumefix.LiveWith(t, []model.Runner{{ID: "r1", CurrentChatID: "t1"}})
	_, ok := live.MarkExiting("r1", model.AgentExitExited)
	require.True(t, ok)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := haltfix.NewStopEnd(preparefix.NewFakeLedger(), live, &haltfix.FakeStopEnder{}).End(ctx, "t1", fakeStopInterrupts{})
	require.ErrorIs(t, err, context.Canceled)
}
