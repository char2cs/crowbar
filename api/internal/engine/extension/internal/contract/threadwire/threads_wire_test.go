package threadwire_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadwire"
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
	wired := threadwire.Thread(threadview.ThreadInfo{ID: "thread-1", State: tt.state, LastTurn: &threadview.TurnInfo{ID: "t", Status: tt.status}})

	require.Equal(t, tt.want, wired.State)
	require.Equal(t, tt.turn, wired.LastTurn.Status)
}
