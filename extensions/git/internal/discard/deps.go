package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard/port"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
)

type Deps struct {
	Folders    tree.Folders
	Threads    tree.Threads
	Worktrees  tree.Worktrees
	Ownership  port.Ownership
	Risks      risk.Assessor
	Repos      port.Repos
	Operations port.Operations
	Git        port.Git
	Logger     port.Logger
	Checkouts  port.Checkouts
}
