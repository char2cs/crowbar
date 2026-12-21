package move_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/require"
)

type moveWaitingCase struct {
	name    string
	sweep   move.FakeSweep
	Rows    map[string][]ledger.Row
	want    []string
	wantErr string
}

func (c moveWaitingCase) run(
	t *testing.T,
) {
	t.Helper()
	store := move.NewFakeLedger()
	for id, rows := range c.Rows {
		_, _, err := store.Append(context.Background(), id, rows...)
		require.NoError(t, err)
	}
	got, err := move.NewWaiter(c.sweep, store).Threads(context.Background())
	move.RequireFailure(t, err, c.wantErr)
	require.Equal(t, c.want, got)
}

func TestMoveWaitingThreads(t *testing.T) {
	requested := move.MoveRow(t, runner.Move{Phase: runner.MoveRequested, RequestID: "m1", To: "f1"})
	tests := []moveWaitingCase{
		{
			name:  "only quiet threads with a move are listed",
			sweep: move.FakeSweep{Open: []string{"t1", "t2", "t3"}},
			Rows: map[string][]ledger.Row{
				"t1": {requested},
				"t2": append(move.RunningTurnRows(t, "r1"), requested),
			},
			want: []string{"t1"},
		},
		{name: "no open thread lists nothing", sweep: move.FakeSweep{}},
		{name: "a failed sweep is reported", sweep: move.FakeSweep{Err: errors.New("down")}, wantErr: "down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
