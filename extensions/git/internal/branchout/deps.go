package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/port"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/work"
)

type Deps struct {
	Threads    thread.Store
	Notices    notice.Store
	Folders    port.Folders
	Allocator  port.Allocator
	Keys       owner.Keys
	Git        port.Git
	Worktrees  work.Tree
	Operations work.Operations
	Names      work.Names
	Locks      port.Locks
	Chips      port.Chips
	Logger     port.Logger
}
