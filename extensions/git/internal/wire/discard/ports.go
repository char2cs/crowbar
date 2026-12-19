package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard/port"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/discard/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/discard/internal/risk"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/discard/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/discard/internal/thread"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type Ports struct {
	Folders    row.Folders
	Locks      wirefolder.Checker
	Worktrees  row.Lister
	Threads    thread.Threads
	Checkouts  tree.Worktrees
	Roots      worktree.Roots
	Merge      risk.Merge
	Defaults   risk.Defaults
	Operations operation.Operations
	Git        port.Git
	Logger     port.Logger
}
