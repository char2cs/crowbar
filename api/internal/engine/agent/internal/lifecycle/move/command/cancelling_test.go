package command_test

import (
	"context"
	"testing"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move/command"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/stretchr/testify/require"
)

type moveCancelCase struct {
	name        string
	Rows        []ledger.Row
	request     string
	wantPending bool
	wantErr     error
	want        string
	wantRows    int
}

func (c moveCancelCase) run(
	t *testing.T,
) {
	t.Helper()
	store := command.StoreWith(t, c.Rows)
	withdrawal := ledgermove.Withdrawal{RequestID: c.request, Reason: "user"}
	withdrawn, err := command.NewCancel(store, command.FakeSnapshots{}).Cancel(context.Background(), "t1", withdrawal)
	require.ErrorIs(t, err, c.wantErr)
	require.Equal(t, c.want, withdrawn)
	require.Len(t, store.Kinds(), c.wantRows)
	st, err := store.State(context.Background(), "t1")
	require.NoError(t, err)
	_, pending := st.PendingMove()
	require.Equal(t, c.wantPending, pending)
}

func TestMoveCancelCancel(t *testing.T) {
	requested := command.MoveRow(t, runner.Move{Phase: runner.MoveRequested, RequestID: "m1", To: "f1"})
	applying := command.MoveRow(t, runner.Move{Phase: runner.MoveApplying, RequestID: "m1", To: "f1"})
	tests := []moveCancelCase{
		{name: "a requested move is withdrawn", Rows: []ledger.Row{requested}, want: "m1", wantRows: 2},
		{name: "the move of a request is withdrawn", Rows: []ledger.Row{requested}, request: "m1", want: "m1", wantRows: 2},
		{name: "the move of another request stays", Rows: []ledger.Row{requested}, request: "m2", wantPending: true, wantRows: 1},
		{name: "a move being applied is left to finish and says so", Rows: []ledger.Row{applying}, wantErr: submission.ErrMoveUnderWay, wantPending: true, wantRows: 1},
		{name: "a thread without a move writes nothing"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestMoveCancelCancelPending(t *testing.T) {
	requested := runner.Move{Phase: runner.MoveRequested, RequestID: "m1", To: "f1"}
	st, err := command.StoreWith(t, []ledger.Row{command.MoveRow(t, requested)}).State(context.Background(), "t1")
	require.NoError(t, err)
	rows, err := command.NewCancel(command.NewFakeLedger(), command.FakeSnapshots{}).CancelPending(st, "stopped")
	require.NoError(t, err)
	require.Len(t, rows, 1)
	closed, err := ledger.DecodeBody[runner.Move](rows[0])
	require.NoError(t, err)
	require.Equal(t, runner.Move{Phase: runner.MoveCancelled, RequestID: "m1", To: "f1", Reason: "stopped"}, closed)
}
