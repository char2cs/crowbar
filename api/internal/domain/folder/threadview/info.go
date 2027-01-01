package threadview

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Info struct {
	ID           thread.ID
	SpaceID      string
	FolderID     string
	Title        string
	Provider     string
	CreatedBy    extension.ID
	CreatedAt    time.Time
	LiveRunnerID string
	State        State
	LastTurn     *Turn
	PendingMove  folder.Key
	MovingTo     *folder.Placement
	MoveFailed   string
	Asking       bool
}
