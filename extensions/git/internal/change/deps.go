package change

import (
	"github.com/char2cs/crowbar/extensions/git/internal/change/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/change/port"
)

type Deps struct {
	Folders    folder.Folders
	Status     port.StatusReader
	Diff       port.DiffReader
	Threads    port.Threads
	Strategies port.Strategies
	Pulls      port.Pulls
	Logger     port.Logger
}
