package command_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/haltfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/resumefix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/internal/fixture/unviewedfix"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move"
)

type moveRequestCase struct {
	name      string
	Rows      []ledger.Row
	move      runner.Move
	wantReady bool
	wantKinds int
	wantID    string
}

func (c moveRequestCase) run(
	t *testing.T,
) {
	t.Helper()
	store := haltfix.StoreWith(t, c.Rows)
	ready, err := move.NewRequest(store, resumefix.FakeSnapshots{}).Request(context.Background(), "t1", c.move)
	require.NoError(t, err)
	require.Equal(t, c.wantReady, ready)
	require.Len(t, store.Kinds(), c.wantKinds)
	st, err := store.State(context.Background(), "t1")
	require.NoError(t, err)
	pending, ok := st.PendingMove()
	require.True(t, ok)
	require.Equal(t, c.wantID, pending.RequestID)
	require.Equal(t, runner.MoveRequested, pending.Phase)
}

func TestMoveRequestRequest(t *testing.T) {
	first := runner.Move{RequestID: "m1", To: "f1"}
	second := runner.Move{RequestID: "m2", To: "f2"}
	prior := unviewedfix.MoveRow(t, runner.Move{Phase: runner.MoveRequested, RequestID: "m1", To: "f1"})
	tests := []moveRequestCase{
		{name: "an idle thread is ready at once", move: first, wantReady: true, wantKinds: 1, wantID: "m1"},
		{name: "a running turn makes the move wait", Rows: haltfix.RunningTurnRows(t, "r1"), move: first, wantKinds: 2, wantID: "m1"},
		{
			name: "a newer request replaces the pending one", Rows: []ledger.Row{prior}, move: second,
			wantReady: true, wantKinds: 3, wantID: "m2",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
