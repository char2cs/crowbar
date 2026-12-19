package threadview

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Info struct {
	ID          thread.ID
	SpaceID     string
	FolderID    string
	Title       string
	Provider    string
	State       State
	LastTurn    *Turn
	PendingMove folder.Key
	MoveFailed  string
}
