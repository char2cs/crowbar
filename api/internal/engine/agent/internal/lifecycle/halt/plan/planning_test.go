package plan_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/plan"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/require"
)

type stopPlanCase struct {
	name        string
	Rows        []ledger.Row
	moveErr     error
	wantRunning bool
	wantKinds   []ledger.Kind
	wantErr     bool
}

func (c stopPlanCase) run(
	t *testing.T,
) {
	t.Helper()
	st, err := plan.StoreWith(t, c.Rows).State(context.Background(), "t1")
	require.NoError(t, err)
	moves := &plan.FakeStopMoves{Err: c.moveErr}
	stopPlan := plan.NewPlan(plan.FakeStopTurns{}.LiveDiff, moves.CancelPending, "t1", "r1", "", plan.Stopped)
	rows, err := stopPlan.Decide(st)
	require.Equal(t, c.wantErr, err != nil)
	require.Equal(t, c.wantRunning, stopPlan.Running())
	require.Equal(t, []string{"stopped"}, moves.Reasons)
	require.Equal(t, c.wantKinds, kindsOf(rows))
}

func kindsOf(
	rows []ledger.Row,
) (
	kinds []ledger.Kind,
) {
	for _, row := range rows {
		kinds = append(kinds, row.Kind)
	}
	return kinds
}

func TestStopPlanDecide(t *testing.T) {
	tests := []stopPlanCase{
		{
			name: "running turn is ended and marked stopped", Rows: plan.RunningTurnRows(t, "r1"), wantRunning: true,
			wantKinds: []ledger.Kind{ledger.KindTurnEnded, ledger.KindMarker},
		},
		{name: "idle thread has nothing to end"},
		{name: "move cancellation fails", Rows: plan.RunningTurnRows(t, "r1"), moveErr: errors.New("move"), wantRunning: true, wantErr: true, wantKinds: []ledger.Kind{ledger.KindTurnEnded}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
