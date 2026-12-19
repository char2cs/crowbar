package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type testThreadsWireStateCase struct {
	name   string
	state  model.ThreadState
	status model.TurnStatus
	want   runtime.ThreadState
	turn   runtime.TurnStatus
}

func TestThreadsWireStates(t *testing.T) {
	tests := []testThreadsWireStateCase{
		{name: "pending and running", state: model.ThreadPending, status: model.TurnRunning, want: runtime.ThreadStatePending, turn: runtime.TurnStatusRunning},
		{name: "ready and done", state: model.ThreadReady, status: model.TurnDone, want: runtime.ThreadStateReady, turn: runtime.TurnStatusDone},
		{name: "running and failed", state: model.ThreadRunning, status: model.TurnFailed, want: runtime.ThreadStateRunning, turn: runtime.TurnStatusFailed},
		{name: "failed and cancelled", state: model.ThreadFailed, status: model.TurnCancelled, want: runtime.ThreadStateFailed, turn: runtime.TurnStatusCancelled},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsWireStateCase) run(t *testing.T) {
	rig := newThreadsRig()
	rig.hold(rigFolderKey, model.ThreadInfo{ID: rigThread, State: tt.state, LastTurn: &model.TurnInfo{ID: "t", Status: tt.status}})

	result, err := rig.api().List(rig.ctx(origin.User(), ""), rigFolderKey)

	require.NoError(t, err)
	require.Equal(t, tt.want, result.Ok[0].State)
	require.Equal(t, tt.turn, result.Ok[0].LastTurn.Status)
}
