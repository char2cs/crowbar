package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/state"
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/turn"
)

type (
	Spec       = state.Spec
	Thread     = state.Thread
	State      = state.State
	Turn       = turn.Turn
	TurnStatus = turn.Status
)

const (
	StatePending = state.Pending
	StateReady   = state.Ready
	StateRunning = state.Running
	StateFailed  = state.Failed

	TurnRunning   = turn.Running
	TurnDone      = turn.Done
	TurnFailed    = turn.Failed
	TurnCancelled = turn.Cancelled
)
