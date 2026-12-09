package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

type reconcileMovesCase struct {
	name        string
	phase       string
	applyErr    error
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
		rows = []ledger.Row{moveRow(t, ledger.Move{Phase: c.phase, RequestID: "m1", To: "f1", Note: "on branch x"})}
	}
	applier := &fakeMoveApplier{applyErr: c.applyErr}
	err := lifecycle.NewReconcileMoves(storeWith(t, rows), applier).Repair(context.Background(), "t1")
	requireFailure(t, err, c.wantErr)
	require.Equal(t, c.wantApplied, applier.applied)
	require.Equal(t, c.wantNotes, applier.notes)
}

func TestReconcileMovesRepair(t *testing.T) {
	tests := []reconcileMovesCase{
		{
			name: "a move left applying is applied again with its note", phase: ledger.MoveApplying,
			wantApplied: []string{"t1/m1"}, wantNotes: []string{"on branch x"},
		},
		{name: "a move still requested is left alone", phase: ledger.MoveRequested},
		{name: "a thread without a move is left alone"},
		{
			name: "a failing repair is reported", phase: ledger.MoveApplying, applyErr: errors.New("path gone"),
			wantApplied: []string{"t1/m1"}, wantNotes: []string{"on branch x"}, wantErr: "path gone",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
