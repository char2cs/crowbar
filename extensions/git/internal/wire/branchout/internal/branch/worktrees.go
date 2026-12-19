package branch

import (
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type Worktrees interface {
	AddBranch(
		repo string,
		path string,
		branch string,
		start string,
	) (
		added worktree.Added,
		err error,
	)
	Remove(
		repo string,
		path string,
	)
}
