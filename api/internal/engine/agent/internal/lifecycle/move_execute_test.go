package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	asynxmodels "github.com/char2cs/asynx/models"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/fault"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/hold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type fakeMoveApplier struct {
	applyErr error
	applied  []string
	notes    []string
	failed   []string
}

func (a *fakeMoveApplier) ApplyMove(
	_ context.Context,
	id string,
	requestID string,
	note string,
) error {
	a.applied = append(a.applied, id+"/"+requestID)
	a.notes = append(a.notes, note)
	return a.applyErr
}

func (a *fakeMoveApplier) FailMove(
	_ context.Context,
	id string,
	requestID string,
	reason string,
) error {
	a.failed = append(a.failed, id+"/"+requestID+"/"+reason)
	return nil
}

type fakeMovePrepares struct {
	prepare string
}

func (p fakeMovePrepares) PrepareOf(
	_ ledger.Move,
) string {
	return p.prepare
}

type fakeMoveEnder struct {
	live  *lifecycle.RunnerLive
	err   error
	quits []string
}

func (e *fakeMoveEnder) Quit(
	_ context.Context,
	runner session.Runner,
	cause string,
) error {
	e.quits = append(e.quits, runner.ID+"/"+cause)
	if e.err != nil {
		return e.err
	}
	e.live.Remove(runner.ID)
	return nil
}

type moveExecuteCase struct {
	name        string
	phase       string
	busy        bool
	runner      bool
	prepare     string
	note        string
	applyErr    error
	quitErr     error
	wantRan     bool
	wantErr     string
	wantApplied []string
	wantNotes   []string
	wantFailed  []string
	wantQuits   []string
	wantFacts   int
}

func (c moveExecuteCase) run(
	t *testing.T,
) {
	t.Helper()
	var rows []ledger.Row
	if c.busy {
		rows = runningTurnRows(t, "r1")
	}
	if c.phase != "" {
		rows = append(rows, moveRow(t, ledger.Move{Phase: c.phase, RequestID: "m1", To: "f1", Note: c.note}))
	}
	store := storeWith(t, rows)
	var runners []session.Runner
	if c.runner {
		runners = []session.Runner{{ID: "r1", CurrentChatID: "t1"}}
	}
	live := liveWith(t, runners)
	ender := &fakeMoveEnder{live: live, err: c.quitErr}
	applier := &fakeMoveApplier{applyErr: c.applyErr}
	emitter := &dueRecorder{}
	records := &fakeRecords{records: map[string]record.Record{"t1": {ID: "t1", SpaceID: "s1"}}}
	holds := hold.NewHolds(hold.NewLocks(), hold.NewParks())
	execute := lifecycle.NewMoveExecute(
		holds, store, live, ender, fakeMovePrepares{prepare: c.prepare},
		lifecycle.NewDueEmit(records, emitter), applier, fakeSnapshots{},
	)
	ran, err := execute.Execute(context.Background(), "t1")
	requireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantRan, ran)
	require.Equal(t, c.wantApplied, applier.applied)
	require.Equal(t, c.wantNotes, applier.notes)
	require.Equal(t, c.wantFailed, applier.failed)
	require.Equal(t, c.wantQuits, ender.quits)
	require.Len(t, emitter.payloads, c.wantFacts)
}

func TestMoveExecuteExecute(t *testing.T) {
	tests := []moveExecuteCase{
		{name: "a thread without a move does nothing"},
		{name: "a move waits for the running turn", phase: ledger.MoveRequested, busy: true},
		{
			name: "a quiet move applies directly", phase: ledger.MoveRequested,
			wantRan: true, wantApplied: []string{"t1/m1"}, wantNotes: []string{""},
		},
		{
			name: "a prepared move applies with the note its prepare returned", phase: ledger.MoveRequested, note: "carried",
			wantRan: true, wantApplied: []string{"t1/m1"}, wantNotes: []string{"carried"},
		},
		{
			name: "a live agent is ended before the move applies", phase: ledger.MoveRequested, runner: true,
			wantRan: true, wantApplied: []string{"t1/m1"}, wantNotes: []string{""}, wantQuits: []string{"r1/rebound"},
		},
		{
			name: "a prepare action makes the move due and applies nothing", phase: ledger.MoveRequested,
			prepare: "git.branch-out-cut", wantRan: true, wantFacts: 1,
		},
		{
			name: "a prepared move already applying is repaired directly", phase: ledger.MoveApplying,
			prepare: "git.branch-out-cut", wantRan: true, wantApplied: []string{"t1/m1"}, wantNotes: []string{""},
		},
		{
			name: "a move whose parent waits is left queued", phase: ledger.MoveRequested,
			applyErr: ledger.ErrMoveWaits, wantApplied: []string{"t1/m1"}, wantNotes: []string{""},
		},
		{
			name: "a busy target is left queued", phase: ledger.MoveRequested,
			applyErr: fault.ErrMoveTargetBusy, wantApplied: []string{"t1/m1"}, wantNotes: []string{""},
		},
		{
			name: "a refused move ends failed", phase: ledger.MoveRequested, applyErr: errors.New("target gone"),
			wantRan: true, wantErr: "target gone", wantApplied: []string{"t1/m1"}, wantNotes: []string{""}, wantFailed: []string{"t1/m1/target gone"},
		},
		{
			name: "a move cut short by the engine shutting down stays pending", phase: ledger.MoveRequested,
			applyErr: asynxmodels.ErrShuttingDown, wantErr: "shutting down", wantApplied: []string{"t1/m1"}, wantNotes: []string{""},
		},
		{
			name: "an agent that will not end blocks the move", phase: ledger.MoveRequested, runner: true,
			quitErr: errors.New("stuck"), wantErr: "stuck", wantQuits: []string{"r1/rebound"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
