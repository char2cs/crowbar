package shutdown_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
)

type fakeStopInterrupts struct {
	interrupt func(context.Context)
}

func (i fakeStopInterrupts) For(
	_ context.Context,
	_ model.Runner,
) func(context.Context) {
	return i.interrupt
}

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
	store := haltfix.StoreWith(t, c.Rows)
	ender := &haltfix.FakeStopEnder{MarkOK: c.MarkOK}
	background := presence.NewBackground()
	called := make(chan struct{}, 1)
	interrupts := fakeStopInterrupts{}
	if c.interrupting {
		interrupts.interrupt = func(context.Context) { called <- struct{}{} }
	}
	moves := &haltfix.FakeStopMoves{Err: c.moveErr}
	runner := halt.NewStopRunner(store, haltfix.FakeStopTurns{}, moves, ender, background)
	retiring, err := runner.Stop(context.Background(), "t1", model.Runner{ID: "r1"}, interrupts)
	capabilityfix.RequireFailure(t, err, c.wantErr)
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
			name: "running turn is ended and the runner marked", Rows: haltfix.RunningTurnRows(t, "r1"), MarkOK: true,
			wantRetiring: true, wantMarked: []string{"r1/stopped"}, wantKinds: ended,
		},
		{
			name: "interrupting keeps the runner alive", Rows: haltfix.RunningTurnRows(t, "r1"), interrupting: true, MarkOK: true,
			wantCalled: true, wantKinds: ended,
		},
		{name: "idle runner is marked even with an interrupt", interrupting: true, MarkOK: true, wantRetiring: true, wantMarked: []string{"r1/stopped"}},
		{name: "already marked by someone else", Rows: haltfix.RunningTurnRows(t, "r1"), wantMarked: []string{"r1/stopped"}, wantKinds: ended},
		{name: "move cancellation fails", Rows: haltfix.RunningTurnRows(t, "r1"), moveErr: errors.New("move"), wantErr: "move"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
