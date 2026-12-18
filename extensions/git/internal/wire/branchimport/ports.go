package branchimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/env"
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/work"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Ports struct {
	Listing    store.Listing
	Upserts    store.Upserts
	Allocator  work.Allocator
	Threads    Threads
	Operations Starter
	Checkouts  repo.Checkouts
	Holders    repo.Holders
	Detacher   repo.Detacher
	Remotes    repo.Remotes
	Forge      repo.Forge
	Locks      work.Locks
	Actions    env.Actions
	Git        Git
	Logger     env.Logger
}
