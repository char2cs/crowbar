package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
)

type ThreadInfo struct {
	ID          string
	SpaceID     string
	FolderID    *string
	Title       string
	Provider    string
	State       string
	LastTurn    *turn.TurnInfo
	PendingMove *string
	MoveFailed  *string
}
