package command_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/preparefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/unviewedfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move"
)

type moveCancelCase struct {
	name        string
	Rows        []ledger.Row
	wantPending bool
	wantRows    int
}

func (c moveCancelCase) run(
	t *testing.T,
) {
	t.Helper()
	store := haltfix.StoreWith(t, c.Rows)
	err := move.NewCancel(store, resumefix.FakeSnapshots{}).Cancel(context.Background(), "t1", "user")
	require.NoError(t, err)
	require.Len(t, store.Kinds(), c.wantRows)
	st, err := store.State(context.Background(), "t1")
	require.NoError(t, err)
	_, pending := st.PendingMove()
	require.Equal(t, c.wantPending, pending)
}

func TestMoveCancelCancel(t *testing.T) {
	requested := unviewedfix.MoveRow(t, runner.Move{Phase: runner.MoveRequested, RequestID: "m1", To: "f1"})
	applying := unviewedfix.MoveRow(t, runner.Move{Phase: runner.MoveApplying, RequestID: "m1", To: "f1"})
	tests := []moveCancelCase{
		{name: "a requested move is withdrawn", Rows: []ledger.Row{requested}, wantRows: 2},
		{name: "a move being applied is left to finish", Rows: []ledger.Row{applying}, wantPending: true, wantRows: 1},
		{name: "a thread without a move writes nothing"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestMoveCancelCancelPending(t *testing.T) {
	requested := runner.Move{Phase: runner.MoveRequested, RequestID: "m1", To: "f1"}
	st, err := haltfix.StoreWith(t, []ledger.Row{unviewedfix.MoveRow(t, requested)}).State(context.Background(), "t1")
	require.NoError(t, err)
	rows, err := move.NewCancel(preparefix.NewFakeLedger(), resumefix.FakeSnapshots{}).CancelPending(st, "stopped")
	require.NoError(t, err)
	require.Len(t, rows, 1)
	closed, err := ledger.DecodeBody[runner.Move](rows[0])
	require.NoError(t, err)
	require.Equal(t, runner.Move{Phase: runner.MoveCancelled, RequestID: "m1", To: "f1", Reason: "stopped"}, closed)
}
