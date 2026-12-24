package change

import (
	"github.com/char2cs/crowbar/extensions/git/internal/change/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/change/port"
	"github.com/char2cs/crowbar/extensions/git/internal/change/port/conversation"
)

type Deps struct {
	Folders    folder.Store
	Status     port.StatusReader
	Diff       port.DiffReader
	Threads    conversation.Threads
	Titles     conversation.Titles
	Strategies port.Strategies
	Pulls      port.Pulls
	Logger     port.Logger
}
