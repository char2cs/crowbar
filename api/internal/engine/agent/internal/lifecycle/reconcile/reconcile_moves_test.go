package reconcile_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/movefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/unviewedfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/reconcile"
)

type reconcileMovesCase struct {
	name        string
	phase       string
	ApplyErr    error
	wantApplied []string
	wantNotes   []string
	wantErr     string
}

func (c reconcileMovesCase) run(
	t *testing.T,
) {
	t.Helper()
	var rows []ledger.Row
	if c.phase != "" {
		rows = []ledger.Row{unviewedfix.MoveRow(t, runner.Move{Phase: c.phase, RequestID: "m1", To: "f1", Note: "on branch x"})}
	}
	applier := &movefix.FakeMoveApplier{ApplyErr: c.ApplyErr}
	err := reconcile.NewMoves(haltfix.StoreWith(t, rows), applier).Repair(context.Background(), "t1")
	capabilityfix.RequireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantApplied, applier.Applied)
	require.Equal(t, c.wantNotes, applier.Notes)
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
			name: "a failing repair is reported", phase: runner.MoveApplying, ApplyErr: errors.New("path gone"),
			wantApplied: []string{"t1/m1"}, wantNotes: []string{"on branch x"}, wantErr: "path gone",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
