package branchimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/env"
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/branchimport/work"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport/internal/branch"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchimport/internal/thread"
)

type Ports struct {
	Listing    store.Listing
	Upserts    store.Upserts
	Allocator  work.Allocator
	Threads    thread.Threads
	Operations operation.Starter
	Checkouts  repo.Checkouts
	Holders    repo.Holders
	Detacher   repo.Detacher
	Remotes    repo.Remotes
	Forge      repo.Forge
	Locks      work.Locks
	Actions    env.Actions
	Git        branch.Git
	Logger     env.Logger
}
