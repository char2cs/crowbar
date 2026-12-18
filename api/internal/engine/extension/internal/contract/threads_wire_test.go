package contract_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type testThreadsWireStateCase struct {
	name   string
	state  model.ThreadState
	status model.TurnStatus
	want   wit.ThreadState
	turn   wit.TurnStatus
}

func TestThreadsWireStates(t *testing.T) {
	tests := []testThreadsWireStateCase{
		{name: "pending and running", state: model.ThreadPending, status: model.TurnRunning, want: wit.ThreadStatePending, turn: wit.TurnStatusRunning},
		{name: "ready and done", state: model.ThreadReady, status: model.TurnDone, want: wit.ThreadStateReady, turn: wit.TurnStatusDone},
		{name: "running and failed", state: model.ThreadRunning, status: model.TurnFailed, want: wit.ThreadStateRunning, turn: wit.TurnStatusFailed},
		{name: "failed and cancelled", state: model.ThreadFailed, status: model.TurnCancelled, want: wit.ThreadStateFailed, turn: wit.TurnStatusCancelled},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsWireStateCase) run(t *testing.T) {
	rig := newThreadsRig()
	rig.hold(rigFolderKey, model.ThreadInfo{ID: rigThread, State: tt.state, LastTurn: &model.TurnInfo{ID: "t", Status: tt.status}})

	result, err := rig.api().List(rig.ctx(domain.UserOrigin(), ""), rigFolderKey)

	require.NoError(t, err)
	require.Equal(t, tt.want, result.Ok[0].State)
	require.Equal(t, tt.turn, result.Ok[0].LastTurn.Status)
}
