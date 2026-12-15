package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
)

type Ports struct {
	Folders    Folders
	Lister     Lister
	Locks      Checker
	Threads    integrate.Threads
	Operations Operations
	Merging    integrate.Merging
	Git        integrate.Git
	Files      Files
	Strategies integrate.Strategies
	Listing    folder.Listing
	Refresher  folder.Refresher
	Logger     integrate.Logger
}
