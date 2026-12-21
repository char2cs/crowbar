package halt_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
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
	st, err := haltfix.StoreWith(t, c.Rows).State(context.Background(), "t1")
	require.NoError(t, err)
	moves := &haltfix.FakeStopMoves{Err: c.moveErr}
	plan := halt.NewStopPlan(haltfix.FakeStopTurns{}, moves, "t1", "r1", "")
	rows, err := plan.Decide(st)
	require.Equal(t, c.wantErr, err != nil)
	require.Equal(t, c.wantRunning, plan.Running())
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
			name: "running turn is ended and marked stopped", Rows: haltfix.RunningTurnRows(t, "r1"), wantRunning: true,
			wantKinds: []ledger.Kind{ledger.KindTurnEnded, ledger.KindMarker},
		},
		{name: "idle thread has nothing to end"},
		{name: "move cancellation fails", Rows: haltfix.RunningTurnRows(t, "r1"), moveErr: errors.New("move"), wantRunning: true, wantErr: true, wantKinds: []ledger.Kind{ledger.KindTurnEnded}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}
