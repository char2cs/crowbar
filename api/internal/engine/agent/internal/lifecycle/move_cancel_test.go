package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

type moveCancelCase struct {
	name        string
	rows        []ledger.Row
	wantPending bool
	wantRows    int
}

func (c moveCancelCase) run(
	t *testing.T,
) {
	t.Helper()
	store := storeWith(t, c.rows)
	err := lifecycle.NewMoveCancel(store, fakeSnapshots{}).Cancel(context.Background(), "t1", "user")
	require.NoError(t, err)
	require.Len(t, store.kinds(), c.wantRows)
	st, err := store.State(context.Background(), "t1")
	require.NoError(t, err)
	_, pending := st.PendingMove()
	require.Equal(t, c.wantPending, pending)
}

func TestMoveCancelCancel(t *testing.T) {
	requested := moveRow(t, ledger.Move{Phase: ledger.MoveRequested, RequestID: "m1", To: "f1"})
	applying := moveRow(t, ledger.Move{Phase: ledger.MoveApplying, RequestID: "m1", To: "f1"})
	tests := []moveCancelCase{
		{name: "a requested move is withdrawn", rows: []ledger.Row{requested}, wantRows: 2},
		{name: "a move being applied is left to finish", rows: []ledger.Row{applying}, wantPending: true, wantRows: 1},
		{name: "a thread without a move writes nothing"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestMoveCancelCancelPending(t *testing.T) {
	requested := ledger.Move{Phase: ledger.MoveRequested, RequestID: "m1", To: "f1"}
	st, err := storeWith(t, []ledger.Row{moveRow(t, requested)}).State(context.Background(), "t1")
	require.NoError(t, err)
	rows, err := lifecycle.NewMoveCancel(newFakeLedger(), fakeSnapshots{}).CancelPending(st, "stopped")
	require.NoError(t, err)
	require.Len(t, rows, 1)
	closed, err := ledger.DecodeBody[ledger.Move](rows[0])
	require.NoError(t, err)
	require.Equal(t, ledger.Move{Phase: ledger.MoveCancelled, RequestID: "m1", To: "f1", Reason: "stopped"}, closed)
}
