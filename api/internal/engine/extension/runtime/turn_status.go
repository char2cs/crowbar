package runtime

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/wacogo"
)

type TurnStatus = wacogo.TurnStatus

const (
	TurnStatusRunning   = wacogo.TurnStatusRunning
	TurnStatusDone      = wacogo.TurnStatusDone
	TurnStatusFailed    = wacogo.TurnStatusFailed
	TurnStatusCancelled = wacogo.TurnStatusCancelled
)
