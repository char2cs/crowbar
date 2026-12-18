package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/port"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/work"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type Ports struct {
	Threads    Threads
	Notices    notice.Notices
	Folders    Folders
	Allocator  port.Allocator
	Git        port.Git
	Worktrees  Worktrees
	Operations Operations
	Names      work.Names
	Locks      Checker
	Listing    store.Listing
	Refresher  store.Refresher
	Logger     port.Logger
}
