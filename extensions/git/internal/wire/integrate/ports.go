package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/repo"
)

type Ports struct {
	Folders    Folders
	Lister     Lister
	Locks      Checker
	Threads    port.Threads
	Operations Operations
	Merging    repo.Merging
	Git        repo.Git
	Files      Files
	Strategies repo.Strategies
	Listing    folder.Listing
	Refresher  folder.Refresher
	Logger     port.Logger
}
