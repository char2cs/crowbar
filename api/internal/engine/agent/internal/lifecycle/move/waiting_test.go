package move_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/capabilityfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/unviewedfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/waitfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/wait"
)

type moveWaitingCase struct {
	name    string
	sweep   waitfix.FakeSweep
	Rows    map[string][]ledger.Row
	want    []string
	wantErr string
}

func (c moveWaitingCase) run(
	t *testing.T,
) {
	t.Helper()
	store := preparefix.NewFakeLedger()
	for id, rows := range c.Rows {
		_, _, err := store.Append(context.Background(), id, rows...)
		require.NoError(t, err)
	}
	got, err := wait.NewMoveWaiting(c.sweep, store).Threads(context.Background())
	capabilityfix.RequireFailure(t, err, c.wantErr)
	require.Equal(t, c.want, got)
}

func TestMoveWaitingThreads(t *testing.T) {
	requested := unviewedfix.MoveRow(t, runner.Move{Phase: runner.MoveRequested, RequestID: "m1", To: "f1"})
	tests := []moveWaitingCase{
		{
			name:  "only quiet threads with a move are listed",
			sweep: waitfix.FakeSweep{Open: []string{"t1", "t2", "t3"}},
			Rows: map[string][]ledger.Row{
				"t1": {requested},
				"t2": append(haltfix.RunningTurnRows(t, "r1"), requested),
			},
			want: []string{"t1"},
		},
		{name: "no open thread lists nothing", sweep: waitfix.FakeSweep{}},
		{name: "a failed sweep is reported", sweep: waitfix.FakeSweep{Err: errors.New("down")}, wantErr: "down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
