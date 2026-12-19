package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/port"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/work"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/branch"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/thread"
)

type Ports struct {
	Threads    thread.Threads
	Notices    notice.Notices
	Folders    row.Folders
	Allocator  port.Allocator
	Git        port.Git
	Worktrees  branch.Worktrees
	Operations operation.Operations
	Names      work.Names
	Locks      row.Checker
	Listing    store.Listing
	Refresher  store.Refresher
	Logger     port.Logger
}
