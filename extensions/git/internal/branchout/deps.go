package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/naming"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/port"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/port/survey"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/thread"
)

type Deps struct {
	Threads    thread.Store
	Notices    notice.Store
	Folders    port.Folders
	Allocator  naming.Allocator
	Keys       owner.Keys
	Git        port.Git
	Worktrees  port.Tree
	Origins    survey.Origins
	Changes    survey.Changes
	Operations operation.Starter
	Names      naming.Names
	Locks      port.Locks
	Chips      port.Chips
	Logger     port.Logger
}
