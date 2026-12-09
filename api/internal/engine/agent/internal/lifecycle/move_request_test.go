package lifecycle_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
)

type moveRequestCase struct {
	name      string
	rows      []ledger.Row
	move      ledger.Move
	wantReady bool
	wantKinds int
	wantID    string
}

func (c moveRequestCase) run(
	t *testing.T,
) {
	t.Helper()
	store := storeWith(t, c.rows)
	ready, err := lifecycle.NewMoveRequest(store, fakeSnapshots{}).Request(context.Background(), "t1", c.move)
	require.NoError(t, err)
	require.Equal(t, c.wantReady, ready)
	require.Len(t, store.kinds(), c.wantKinds)
	st, err := store.State(context.Background(), "t1")
	require.NoError(t, err)
	pending, ok := st.PendingMove()
	require.True(t, ok)
	require.Equal(t, c.wantID, pending.RequestID)
	require.Equal(t, ledger.MoveRequested, pending.Phase)
}

func TestMoveRequestRequest(t *testing.T) {
	first := ledger.Move{RequestID: "m1", To: "f1"}
	second := ledger.Move{RequestID: "m2", To: "f2"}
	prior := moveRow(t, ledger.Move{Phase: ledger.MoveRequested, RequestID: "m1", To: "f1"})
	tests := []moveRequestCase{
		{name: "an idle thread is ready at once", move: first, wantReady: true, wantKinds: 1, wantID: "m1"},
		{name: "a running turn makes the move wait", rows: runningTurnRows(t, "r1"), move: first, wantKinds: 2, wantID: "m1"},
		{
			name: "a newer request replaces the pending one", rows: []ledger.Row{prior}, move: second,
			wantReady: true, wantKinds: 3, wantID: "m2",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
