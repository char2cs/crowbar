package lifecycle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

type fakeSweep struct {
	open       []string
	compacting []string
	err        error
}

func (s fakeSweep) OpenChats(
	_ context.Context,
) (
	[]string,
	error,
) {
	return s.open, s.err
}

func (s fakeSweep) CompactingChats(
	_ context.Context,
) (
	[]string,
	error,
) {
	return s.compacting, s.err
}

func (s fakeSweep) Forget(
	_ context.Context,
	_ string,
) error {
	return nil
}

type moveWaitingCase struct {
	name    string
	sweep   fakeSweep
	rows    map[string][]ledger.Row
	want    []string
	wantErr string
}

func (c moveWaitingCase) run(
	t *testing.T,
) {
	t.Helper()
	store := newFakeLedger()
	for id, rows := range c.rows {
		_, _, err := store.Append(context.Background(), id, rows...)
		require.NoError(t, err)
	}
	got, err := lifecycle.NewMoveWaiting(c.sweep, store).Threads(context.Background())
	requireFailure(t, err, c.wantErr)
	require.Equal(t, c.want, got)
}

func TestMoveWaitingThreads(t *testing.T) {
	requested := moveRow(t, ledger.Move{Phase: ledger.MoveRequested, RequestID: "m1", To: "f1"})
	tests := []moveWaitingCase{
		{
			name:  "only quiet threads with a move are listed",
			sweep: fakeSweep{open: []string{"t1", "t2", "t3"}},
			rows: map[string][]ledger.Row{
				"t1": {requested},
				"t2": append(runningTurnRows(t, "r1"), requested),
			},
			want: []string{"t1"},
		},
		{name: "no open thread lists nothing", sweep: fakeSweep{}},
		{name: "a failed sweep is reported", sweep: fakeSweep{err: errors.New("down")}, wantErr: "down"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
