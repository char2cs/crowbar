package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard/port"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/discard/internal/operation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/discard/internal/risk"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/discard/internal/row"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/discard/internal/thread"
	worktreeport "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
)

type Ports struct {
	Folders    row.Folders
	Locks      row.Checker
	Worktrees  row.Lister
	Threads    thread.Source
	Checkouts  tree.Worktrees
	Roots      worktreeport.Roots
	Merge      risk.Merge
	Defaults   risk.Defaults
	Operations operation.Source
	Git        port.Git
	Logger     port.Logger
	Notes      port.Checkouts
}
