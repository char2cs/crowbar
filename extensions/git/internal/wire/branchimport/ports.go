package branchimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport/internal/branch"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport/internal/thread"
)

type Ports struct {
	Listing    folder.Listing
	Upserts    folder.Upserts
	Allocator  branchimport.Allocator
	Threads    thread.Threads
	Operations operation.Starter
	Checkouts  branchimport.Checkouts
	Holders    branchimport.Holders
	Detacher   branchimport.Detacher
	Remotes    branchimport.Remotes
	Forge      branchimport.Forge
	Locks      branchimport.Locks
	Actions    branchimport.Actions
	Git        branch.Git
	Logger     branchimport.Logger
}
