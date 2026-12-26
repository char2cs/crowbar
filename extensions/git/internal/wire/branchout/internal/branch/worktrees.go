package branch

import (
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type Worktrees interface {
	AddBranch(
		repo string,
		path string,
		branch string,
		start string,
	) (
		added checkout.Added,
		err error,
	)
	Remove(
		repo string,
		path string,
	)
	CaseTwin(
		repo string,
		branch string,
	) (
		twin string,
		err error,
	)
}
