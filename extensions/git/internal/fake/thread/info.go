package thread

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/turn"
)

type Info struct {
	ID          string
	SpaceID     string
	FolderID    *string
	Title       string
	Provider    string
	State       string
	LastTurn    *turn.Info
	PendingMove *string
	MoveFailed  *string
}
