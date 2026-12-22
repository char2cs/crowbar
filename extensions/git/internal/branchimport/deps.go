package branchimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/env"
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Deps struct {
	Listing    store.Listing
	Upserts    store.Upserts
	Allocator  env.Allocator
	Threads    env.Threads
	Operations operation.Operations
	Checkouts  repo.Checkouts
	Holders    repo.Holders
	Tips       repo.Tips
	Detacher   repo.Detacher
	Remotes    repo.Remotes
	Forge      repo.Forge
	Defaults   env.Defaults
	Locks      env.Locks
	Rows       env.Rows
	Logger     env.Logger
}
