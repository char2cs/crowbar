package threadview

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
)

type TurnStatus = threadview.TurnStatus

const (
	TurnRunning   = threadview.TurnRunning
	TurnDone      = threadview.TurnDone
	TurnFailed    = threadview.TurnFailed
	TurnCancelled = threadview.TurnCancelled
)
