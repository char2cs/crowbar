package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type testThreadsWireStateCase struct {
	name   string
	state  threadview.ThreadState
	status threadview.TurnStatus
	want   wittypes.ThreadState
	turn   wittypes.TurnStatus
}

func TestThreadsWireStates(t *testing.T) {
	tests := []testThreadsWireStateCase{
		{name: "pending and running", state: threadview.ThreadPending, status: threadview.TurnRunning, want: wittypes.ThreadStatePending, turn: wittypes.TurnStatusRunning},
		{name: "ready and done", state: threadview.ThreadReady, status: threadview.TurnDone, want: wittypes.ThreadStateReady, turn: wittypes.TurnStatusDone},
		{name: "running and failed", state: threadview.ThreadRunning, status: threadview.TurnFailed, want: wittypes.ThreadStateRunning, turn: wittypes.TurnStatusFailed},
		{name: "failed and cancelled", state: threadview.ThreadFailed, status: threadview.TurnCancelled, want: wittypes.ThreadStateFailed, turn: wittypes.TurnStatusCancelled},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsWireStateCase) run(t *testing.T) {
	rig := newThreadsRig()
	rig.hold(rigFolderKey, threadview.ThreadInfo{ID: rigThread, State: tt.state, LastTurn: &threadview.TurnInfo{ID: "t", Status: tt.status}})

	result, err := rig.api().List(rig.ctx(origin.User(), ""), rigFolderKey)

	require.NoError(t, err)
	require.Equal(t, tt.want, result.Ok[0].State)
	require.Equal(t, tt.turn, result.Ok[0].LastTurn.Status)
}
