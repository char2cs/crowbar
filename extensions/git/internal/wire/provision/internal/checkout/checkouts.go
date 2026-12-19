package checkout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type Checkouts interface {
	Create(
		repo string,
		path string,
		branch string,
		parent worktree.Parent,
	) (
		added worktree.Added,
		err error,
	)
	AddBranch(
		repo string,
		path string,
		branch string,
		start string,
	) (
		added worktree.Added,
		err error,
	)
	AddExisting(
		repo string,
		path string,
		branch string,
	) (
		added worktree.Added,
		err error,
	)
}
