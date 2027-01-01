package command_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move/command"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/submission"

	"github.com/stretchr/testify/require"
)

type moveRequestCase struct {
	name      string
	Rows      []ledger.Row
	move      runner.Move
	owed      bool
	wantReady bool
	wantLater []string
	wantKinds int
	wantID    string
}

func (c moveRequestCase) run(
	t *testing.T,
) {
	t.Helper()
	store := command.StoreWith(t, c.Rows)
	var later []string
	owed := func(
		context.Context,
		string,
	) bool {
		return c.owed
	}
	apply := func(
		_ context.Context,
		threadID string,
	) {
		later = append(later, threadID)
	}
	ready, err := command.NewRequest(store, command.FakeSnapshots{}, owed, apply).Request(context.Background(), "t1", c.move)
	require.NoError(t, err)
	require.Equal(t, c.wantReady, ready)
	require.Equal(t, c.wantLater, later)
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
	prior := command.MoveRow(t, runner.Move{Phase: runner.MoveRequested, RequestID: "m1", To: "f1"})
	tests := []moveRequestCase{
		{name: "an idle thread is ready at once", move: first, wantReady: true, wantKinds: 1, wantID: "m1"},
		{name: "a CLI still at work on what it was handed applies it later", move: first, owed: true, wantLater: []string{"t1"}, wantKinds: 1, wantID: "m1"},
		{name: "a running turn makes the move wait", Rows: command.RunningTurnRows(t, "r1"), move: first, wantKinds: 2, wantID: "m1"},
		{
			name: "a newer request replaces the pending one", Rows: []ledger.Row{prior}, move: second,
			wantReady: true, wantKinds: 3, wantID: "m2",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func TestMoveRequestRequest_AMoveUnderWayIsNotReplacedByTheUser(t *testing.T) {
	applying := command.MoveRow(t, runner.Move{Phase: runner.MoveApplying, RequestID: "m1", To: "f1"})
	store := command.StoreWith(t, []ledger.Row{applying})
	never := func(
		context.Context,
		string,
	) bool {
		return false
	}
	request := command.NewRequest(store, command.FakeSnapshots{}, never, nil)

	_, err := request.Request(context.Background(), "t1", runner.Move{RequestID: "m2", To: "f2", By: event.OriginKindUser})

	require.ErrorIs(t, err, submission.ErrMoveUnderWay)
	require.Len(t, store.Kinds(), 1)
}
