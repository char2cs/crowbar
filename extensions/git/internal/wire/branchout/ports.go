package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/branch"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/thread"
)

type Ports struct {
	Threads    thread.Threads
	Notices    branchout.Notices
	Folders    row.Folders
	Allocator  branchout.Allocator
	Git        branchout.Git
	Worktrees  branch.Worktrees
	Operations operation.Operations
	Names      branchout.Names
	Locks      row.Checker
	Listing    folder.Listing
	Refresher  folder.Refresher
	Logger     branchout.Logger
}
