package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/integrate/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/integrate/internal/restore"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/integrate/internal/row"
)

type Ports struct {
	Folders    row.Folders
	Lister     row.Lister
	Locks      row.Checker
	Threads    integrate.Threads
	Operations operation.Operations
	Merging    integrate.Merging
	Git        integrate.Git
	Files      restore.Files
	Strategies integrate.Strategies
	Listing    store.Listing
	Refresher  store.Refresher
	Logger     integrate.Logger
}
