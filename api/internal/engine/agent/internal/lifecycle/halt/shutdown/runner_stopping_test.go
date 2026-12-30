package shutdown_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/shutdown"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/plan"
)

type stopRunnerCase struct {
	name         string
	Rows         []ledger.Row
	interrupting bool
	MarkOK       bool
	moveErr      error
	wantRetiring bool
	wantMarked   []string
	wantCalled   bool
	wantErr      string
	wantKinds    []ledger.Kind
}

func (c stopRunnerCase) run(
	t *testing.T,
) {
	t.Helper()
	store := shutdown.StoreWith(t, c.Rows)
	ender := &shutdown.FakeStopEnder{MarkOK: c.MarkOK}
	background := presence.NewBackground()
	called := make(chan struct{}, 1)
	var interrupt func(context.Context)
	if c.interrupting {
		interrupt = func(context.Context) { called <- struct{}{} }
	}
	interrupts := func(
		context.Context,
		model.Runner,
	) func(context.Context) {
		return interrupt
	}
	moves := &shutdown.FakeStopMoves{Err: c.moveErr}
	plans := func(
		threadID string,
		runnerID string,
		kept string,
	) shutdown.Planner {
		return plan.NewPlan(shutdown.FakeStopTurns{}.LiveDiff, moves.CancelPending, threadID, runnerID, kept, plan.Stopped)
	}
	runner := shutdown.NewRunner(store, plans, ender.MarkEnding, background)
	retiring, err := runner.Stop(context.Background(), "t1", model.Runner{ID: "r1"}, interrupts)
	shutdown.RequireFailure(t, err, c.wantErr)
	if c.wantCalled {
		<-called
	}
	background.Stop()
	if c.wantErr != "" {
		return
	}
	require.Equal(t, c.wantRetiring, retiring)
	require.Equal(t, c.wantMarked, ender.Marked)
	require.Equal(t, []string{"stopped"}, moves.Reasons)
	requireTail(t, store.Kinds(), c.wantKinds)
}

func requireTail(
	t *testing.T,
	got []ledger.Kind,
	want []ledger.Kind,
) {
	t.Helper()
	if len(want) == 0 {
		return
	}
	require.Equal(t, want, got[len(got)-len(want):])
}

func TestStopRunnerStop(t *testing.T) {
	ended := []ledger.Kind{ledger.KindTurnStarted, ledger.KindTurnEnded, ledger.KindMarker}
	tests := []stopRunnerCase{
		{
			name: "running turn is ended and the runner marked", Rows: shutdown.RunningTurnRows(t, "r1"), MarkOK: true,
			wantRetiring: true, wantMarked: []string{"r1/stopped"}, wantKinds: ended,
		},
		{
			name: "interrupting keeps the runner alive", Rows: shutdown.RunningTurnRows(t, "r1"), interrupting: true, MarkOK: true,
			wantCalled: true, wantKinds: ended,
		},
		{name: "idle runner is marked even with an interrupt", interrupting: true, MarkOK: true, wantRetiring: true, wantMarked: []string{"r1/stopped"}},
		{name: "already marked by someone else", Rows: shutdown.RunningTurnRows(t, "r1"), wantMarked: []string{"r1/stopped"}, wantKinds: ended},
		{name: "move cancellation fails", Rows: shutdown.RunningTurnRows(t, "r1"), moveErr: errors.New("move"), wantErr: "move"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
