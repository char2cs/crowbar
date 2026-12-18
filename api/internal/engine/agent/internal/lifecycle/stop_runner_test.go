package lifecycle_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	threadbackground "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type fakeStopEnder struct {
	mu        sync.Mutex
	marked    []string
	retired   []string
	markOK    bool
	retireErr error
}

func (e *fakeStopEnder) MarkEnding(
	runner session.Runner,
	cause string,
) (
	<-chan struct{},
	bool,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.marked = append(e.marked, runner.ID+"/"+cause)
	return nil, e.markOK
}

func (e *fakeStopEnder) Retire(
	_ context.Context,
	runner session.Runner,
	cause string,
) (
	<-chan struct{},
	error,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.retired = append(e.retired, runner.ID+"/"+cause)
	return nil, e.retireErr
}

type fakeStopTurns struct{}

func (fakeStopTurns) LiveDiff(
	_ string,
	_ string,
) string {
	return "diff"
}

type fakeStopMoves struct {
	err     error
	reasons []string
}

func (m *fakeStopMoves) CancelPending(
	_ transcript.AliasLedgerState,
	reason string,
) (
	[]transcript.AliasLedgerRow,
	error,
) {
	m.reasons = append(m.reasons, reason)
	return nil, m.err
}

type fakeStopInterrupts struct {
	interrupt func(context.Context)
}

func (i fakeStopInterrupts) For(
	_ context.Context,
	_ session.Runner,
) func(context.Context) {
	return i.interrupt
}

type stopRunnerCase struct {
	name         string
	rows         []transcript.AliasLedgerRow
	interrupting bool
	markOK       bool
	moveErr      error
	wantRetiring bool
	wantMarked   []string
	wantCalled   bool
	wantErr      string
	wantKinds    []transcript.AliasLedgerKind
}

func (c stopRunnerCase) run(
	t *testing.T,
) {
	t.Helper()
	store := storeWith(t, c.rows)
	ender := &fakeStopEnder{markOK: c.markOK}
	background := threadbackground.NewBackground()
	called := make(chan struct{}, 1)
	interrupts := fakeStopInterrupts{}
	if c.interrupting {
		interrupts.interrupt = func(context.Context) { called <- struct{}{} }
	}
	moves := &fakeStopMoves{err: c.moveErr}
	runner := lifecycle.NewStopRunner(store, fakeStopTurns{}, moves, ender, background)
	retiring, err := runner.Stop(context.Background(), "t1", session.Runner{ID: "r1"}, interrupts)
	requireFailure(t, err, c.wantErr)
	if c.wantCalled {
		<-called
	}
	background.Stop()
	if c.wantErr != "" {
		return
	}
	require.Equal(t, c.wantRetiring, retiring)
	require.Equal(t, c.wantMarked, ender.marked)
	require.Equal(t, []string{"stopped"}, moves.reasons)
	requireTail(t, store.kinds(), c.wantKinds)
}

func requireTail(
	t *testing.T,
	got []transcript.AliasLedgerKind,
	want []transcript.AliasLedgerKind,
) {
	t.Helper()
	if len(want) == 0 {
		return
	}
	require.Equal(t, want, got[len(got)-len(want):])
}

func TestStopRunnerStop(t *testing.T) {
	ended := []transcript.AliasLedgerKind{ledger.KindTurnStarted, transcript.LedgerKindTurnEnded, transcript.LedgerKindMarker}
	tests := []stopRunnerCase{
		{
			name: "running turn is ended and the runner marked", rows: runningTurnRows(t, "r1"), markOK: true,
			wantRetiring: true, wantMarked: []string{"r1/stopped"}, wantKinds: ended,
		},
		{
			name: "interrupting keeps the runner alive", rows: runningTurnRows(t, "r1"), interrupting: true, markOK: true,
			wantCalled: true, wantKinds: ended,
		},
		{name: "idle runner is marked even with an interrupt", interrupting: true, markOK: true, wantRetiring: true, wantMarked: []string{"r1/stopped"}},
		{name: "already marked by someone else", rows: runningTurnRows(t, "r1"), wantMarked: []string{"r1/stopped"}, wantKinds: ended},
		{name: "move cancellation fails", rows: runningTurnRows(t, "r1"), moveErr: errors.New("move"), wantErr: "move"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
