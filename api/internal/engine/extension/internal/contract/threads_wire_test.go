package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type testThreadsWireStateCase struct {
	name   string
	state  model.ThreadState
	status model.TurnStatus
	want   wittypes.ThreadState
	turn   wittypes.TurnStatus
}

func TestThreadsWireStates(t *testing.T) {
	tests := []testThreadsWireStateCase{
		{name: "pending and running", state: model.ThreadPending, status: model.TurnRunning, want: wittypes.ThreadStatePending, turn: wittypes.TurnStatusRunning},
		{name: "ready and done", state: model.ThreadReady, status: model.TurnDone, want: wittypes.ThreadStateReady, turn: wittypes.TurnStatusDone},
		{name: "running and failed", state: model.ThreadRunning, status: model.TurnFailed, want: wittypes.ThreadStateRunning, turn: wittypes.TurnStatusFailed},
		{name: "failed and cancelled", state: model.ThreadFailed, status: model.TurnCancelled, want: wittypes.ThreadStateFailed, turn: wittypes.TurnStatusCancelled},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsWireStateCase) run(t *testing.T) {
	rig := newThreadsRig()
	rig.hold(rigFolderKey, model.ThreadInfo{ID: rigThread, State: tt.state, LastTurn: &model.TurnInfo{ID: "t", Status: tt.status}})

	result, err := rig.api().List(rig.ctx(origin.UserOrigin(), ""), rigFolderKey)

	require.NoError(t, err)
	require.Equal(t, tt.want, result.Ok[0].State)
	require.Equal(t, tt.turn, result.Ok[0].LastTurn.Status)
}
