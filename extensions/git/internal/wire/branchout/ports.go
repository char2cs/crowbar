package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/folder"
)

type Ports struct {
	Threads    Threads
	Notices    branchout.Notices
	Folders    Folders
	Allocator  branchout.Allocator
	Git        branchout.Git
	Worktrees  Worktrees
	Operations Operations
	Names      branchout.Names
	Locks      Checker
	Listing    folder.Listing
	Refresher  folder.Refresher
	Logger     branchout.Logger
}
