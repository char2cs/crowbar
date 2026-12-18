package branchimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Ports struct {
	Listing    store.Listing
	Upserts    store.Upserts
	Allocator  branchimport.Allocator
	Threads    Threads
	Operations Starter
	Checkouts  branchimport.Checkouts
	Holders    branchimport.Holders
	Detacher   branchimport.Detacher
	Remotes    branchimport.Remotes
	Forge      branchimport.Forge
	Locks      branchimport.Locks
	Actions    branchimport.Actions
	Git        Git
	Logger     branchimport.Logger
}
