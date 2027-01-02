package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/naming"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/port"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/branch"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/origin"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/pending"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/thread"
)

type Ports struct {
	Threads    thread.Source
	Notices    notice.Store
	Folders    row.Folders
	Allocator  naming.Allocator
	Git        port.Git
	Worktrees  branch.Worktrees
	Starts     origin.Starts
	Defaults   origin.Defaults
	Status     pending.Status
	Operations operation.Source
	Names      naming.Names
	Locks      row.Checker
	Listing    store.Listing
	Refresher  store.Refresher
	Logger     port.Logger
}
