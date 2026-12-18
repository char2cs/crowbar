package threadview

import "github.com/char2cs/crowbar/api/internal/domain/folder"

type TurnStatus = folder.TurnStatus

const (
	TurnRunning   = folder.TurnRunning
	TurnDone      = folder.TurnDone
	TurnFailed    = folder.TurnFailed
	TurnCancelled = folder.TurnCancelled
)
