package repair_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile/repair"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/require"
)

type reconcileMovesCase struct {
	name        string
	phase       string
	ApplyErr    error
	wantApplied []string
	wantNotes   []string
	wantFailed  []string
	wantErr     string
}

func (c reconcileMovesCase) run(
	t *testing.T,
) {
	t.Helper()
	var rows []ledger.Row
	if c.phase != "" {
		rows = []ledger.Row{repair.MoveRow(t, runner.Move{Phase: c.phase, RequestID: "m1", To: "f1", Note: "on branch x"})}
	}
	applier := &repair.FakeMoveApplier{ApplyErr: c.ApplyErr}
	err := repair.NewMoves(repair.StoreWith(t, rows), applier).Repair(context.Background(), "t1")
	repair.RequireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantApplied, applier.Applied)
	require.Equal(t, c.wantNotes, applier.Notes)
	require.Equal(t, c.wantFailed, applier.Failed)
}

func TestReconcileMovesRepair(t *testing.T) {
	tests := []reconcileMovesCase{
		{
			name: "a move left applying is applied again with its note", phase: runner.MoveApplying,
			wantApplied: []string{"t1/m1"}, wantNotes: []string{"on branch x"},
		},
		{name: "a move still requested is left alone", phase: runner.MoveRequested},
		{name: "a thread without a move is left alone"},
		{
			name: "a move that is refused is closed with its reason", phase: runner.MoveApplying, ApplyErr: problem.New(problem.NotFound, "no such folder"),
			wantApplied: []string{"t1/m1"}, wantNotes: []string{"on branch x"}, wantFailed: []string{"t1/m1/no such folder"},
		},
		{
			name: "a failing repair is reported", phase: runner.MoveApplying, ApplyErr: errors.New("path gone"),
			wantApplied: []string{"t1/m1"}, wantNotes: []string{"on branch x"}, wantErr: "path gone",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
