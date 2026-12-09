package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type stopPlanCase struct {
	name        string
	rows        []transcript.AliasLedgerRow
	moveErr     error
	wantRunning bool
	wantKinds   []transcript.AliasLedgerKind
	wantErr     bool
}

func (c stopPlanCase) run(
	t *testing.T,
) {
	t.Helper()
	st, err := storeWith(t, c.rows).State(context.Background(), "t1")
	require.NoError(t, err)
	moves := &fakeStopMoves{err: c.moveErr}
	plan := lifecycle.NewStopPlan(fakeStopTurns{}, moves, "t1", "r1", "")
	rows, err := plan.Decide(st)
	require.Equal(t, c.wantErr, err != nil)
	require.Equal(t, c.wantRunning, plan.Running())
	require.Equal(t, []string{"stopped"}, moves.reasons)
	require.Equal(t, c.wantKinds, kindsOf(rows))
}

func kindsOf(
	rows []transcript.AliasLedgerRow,
) (
	kinds []transcript.AliasLedgerKind,
) {
	for _, row := range rows {
		kinds = append(kinds, row.Kind)
	}
	return kinds
}

func TestStopPlanDecide(t *testing.T) {
	tests := []stopPlanCase{
		{
			name: "running turn is ended and marked stopped", rows: runningTurnRows(t, "r1"), wantRunning: true,
			wantKinds: []transcript.AliasLedgerKind{ledger.KindTurnEnded, ledger.KindMarker},
		},
		{name: "idle thread has nothing to end"},
		{name: "move cancellation fails", rows: runningTurnRows(t, "r1"), moveErr: errors.New("move"), wantRunning: true, wantErr: true, wantKinds: []transcript.AliasLedgerKind{ledger.KindTurnEnded}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
