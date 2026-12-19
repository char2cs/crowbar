package state

import (
	"github.com/char2cs/crowbar/extensions/git/internal/host/thread/internal/turn"
)

type Thread struct {
	ID          string
	SpaceID     string
	FolderID    *string
	Title       string
	Provider    string
	State       State
	LastTurn    *turn.Turn
	PendingMove *string
	MoveFailed  *string
}
