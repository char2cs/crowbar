package wire_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/host/threadhost/threadtest"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

type testThreadsWireStateCase struct {
	name   string
	state  threadview.ThreadState
	status threadview.TurnStatus
	want   runtime.ThreadState
	turn   runtime.TurnStatus
}

func TestThreadsWireStates(t *testing.T) {
	tests := []testThreadsWireStateCase{
		{name: "pending and running", state: threadview.ThreadPending, status: threadview.TurnRunning, want: runtime.ThreadStatePending, turn: runtime.TurnStatusRunning},
		{name: "ready and done", state: threadview.ThreadReady, status: threadview.TurnDone, want: runtime.ThreadStateReady, turn: runtime.TurnStatusDone},
		{name: "running and failed", state: threadview.ThreadRunning, status: threadview.TurnFailed, want: runtime.ThreadStateRunning, turn: runtime.TurnStatusFailed},
		{name: "failed and cancelled", state: threadview.ThreadFailed, status: threadview.TurnCancelled, want: runtime.ThreadStateFailed, turn: runtime.TurnStatusCancelled},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsWireStateCase) run(t *testing.T) {
	rig := threadtest.NewThreadsRig()
	rig.Hold(threadtest.RigFolderKey, threadview.ThreadInfo{ID: threadtest.RigThread, State: tt.state, LastTurn: &threadview.TurnInfo{ID: "t", Status: tt.status}})

	result, err := rig.Api().List(rig.Ctx(domain.UserOrigin(), ""), threadtest.RigFolderKey)

	require.NoError(t, err)
	require.Equal(t, tt.want, result.Ok[0].State)
	require.Equal(t, tt.turn, result.Ok[0].LastTurn.Status)
}
