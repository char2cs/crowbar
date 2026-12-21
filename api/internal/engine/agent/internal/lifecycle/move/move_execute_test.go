package move_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/exclusion"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	modelrunner "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/lease"

	asynxmodels "github.com/char2cs/asynx/models"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/due"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/duefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/movefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/unviewedfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move"
)

type fakeMovePrepares struct {
	Prepare string
}

func (p fakeMovePrepares) PrepareOf(
	_ modelrunner.Move,
) string {
	return p.Prepare
}

type fakeMoveEnder struct {
	Live  table.Table[runlive.RunnerExit]
	Err   error
	quits []string
}

func (e *fakeMoveEnder) Quit(
	_ context.Context,
	runner model.Runner,
	cause string,
) error {
	e.quits = append(e.quits, runner.ID+"/"+cause)
	if e.Err != nil {
		return e.Err
	}
	e.Live.Remove(runner.ID)
	return nil
}

type moveExecuteCase struct {
	name        string
	phase       string
	busy        bool
	Runner      bool
	Prepare     string
	note        string
	ApplyErr    error
	QuitErr     error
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
		rows = haltfix.RunningTurnRows(t, "r1")
	}
	if c.phase != "" {
		rows = append(rows, unviewedfix.MoveRow(t, modelrunner.Move{Phase: c.phase, RequestID: "m1", To: "f1", Note: c.note}))
	}
	store := haltfix.StoreWith(t, rows)
	var runners []model.Runner
	if c.Runner {
		runners = []model.Runner{{ID: "r1", CurrentChatID: "t1"}}
	}
	live := resumefix.LiveWith(t, runners)
	ender := &fakeMoveEnder{Live: live, Err: c.QuitErr}
	applier := &movefix.FakeMoveApplier{ApplyErr: c.ApplyErr}
	emitter := &duefix.DueRecorder{}
	records := &preparefix.FakeRecords{Records: map[string]record.Record{"t1": {ID: "t1", SpaceID: "s1"}}}
	holds := lease.NewHolds(exclusion.NewLocks(), exclusion.NewParks())
	execute := move.NewExecute(
		holds, store, live, ender, fakeMovePrepares{Prepare: c.Prepare},
		due.NewEmit(records, emitter), applier, resumefix.FakeSnapshots{},
	)
	ran, err := execute.Execute(context.Background(), "t1")
	capabilityfix.RequireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantRan, ran)
	require.Equal(t, c.wantApplied, applier.Applied)
	require.Equal(t, c.wantNotes, applier.Notes)
	require.Equal(t, c.wantFailed, applier.Failed)
	require.Equal(t, c.wantQuits, ender.quits)
	require.Len(t, emitter.Payloads, c.wantFacts)
}

func TestMoveExecuteExecute(t *testing.T) {
	tests := []moveExecuteCase{
		{name: "a thread without a move does nothing"},
		{name: "a move waits for the running turn", phase: modelrunner.MoveRequested, busy: true},
		{
			name: "a quiet move applies directly", phase: modelrunner.MoveRequested,
			wantRan: true, wantApplied: []string{"t1/m1"}, wantNotes: []string{""},
		},
		{
			name: "a prepared move applies with the note its prepare returned", phase: modelrunner.MoveRequested, note: "carried",
			wantRan: true, wantApplied: []string{"t1/m1"}, wantNotes: []string{"carried"},
		},
		{
			name: "a live agent is ended before the move applies", phase: modelrunner.MoveRequested, Runner: true,
			wantRan: true, wantApplied: []string{"t1/m1"}, wantNotes: []string{""}, wantQuits: []string{"r1/rebound"},
		},
		{
			name: "a prepare action makes the move due and applies nothing", phase: modelrunner.MoveRequested,
			Prepare: "git.branch-out-cut", wantRan: true, wantFacts: 1,
		},
		{
			name: "a prepared move already applying is repaired directly", phase: modelrunner.MoveApplying,
			Prepare: "git.branch-out-cut", wantRan: true, wantApplied: []string{"t1/m1"}, wantNotes: []string{""},
		},
		{
			name: "a move whose parent waits is left queued", phase: modelrunner.MoveRequested,
			ApplyErr: ledger.ErrMoveWaits, wantApplied: []string{"t1/m1"}, wantNotes: []string{""},
		},
		{
			name: "a busy target is left queued", phase: modelrunner.MoveRequested,
			ApplyErr: record.ErrMoveTargetBusy, wantApplied: []string{"t1/m1"}, wantNotes: []string{""},
		},
		{
			name: "a refused move ends failed", phase: modelrunner.MoveRequested, ApplyErr: errors.New("target gone"),
			wantRan: true, wantErr: "target gone", wantApplied: []string{"t1/m1"}, wantNotes: []string{""}, wantFailed: []string{"t1/m1/target gone"},
		},
		{
			name: "a move cut short by the engine shutting down stays pending", phase: modelrunner.MoveRequested,
			ApplyErr: asynxmodels.ErrShuttingDown, wantErr: "shutting down", wantApplied: []string{"t1/m1"}, wantNotes: []string{""},
		},
		{
			name: "an agent that will not end blocks the move", phase: modelrunner.MoveRequested, Runner: true,
			QuitErr: errors.New("stuck"), wantErr: "stuck", wantQuits: []string{"r1/rebound"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
