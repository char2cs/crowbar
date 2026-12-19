package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/port"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/integrate/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/integrate/internal/restore"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/integrate/internal/row"
)

type Ports struct {
	Folders    row.Folders
	Lister     row.Lister
	Locks      row.Checker
	Threads    port.Threads
	Operations operation.Operations
	Merging    repo.Merging
	Git        repo.Git
	Files      restore.Files
	Strategies repo.Strategies
	Listing    store.Listing
	Refresher  store.Refresher
	Logger     port.Logger
}
