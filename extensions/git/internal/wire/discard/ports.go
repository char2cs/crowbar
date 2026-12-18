package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard/port"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type Ports struct {
	Folders    Folders
	Locks      wirefolder.Checker
	Worktrees  Lister
	Threads    Threads
	Checkouts  tree.Worktrees
	Roots      worktree.Roots
	Merge      Merge
	Defaults   Defaults
	Operations Operations
	Git        port.Git
	Logger     port.Logger
}
