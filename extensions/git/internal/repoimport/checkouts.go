package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type Checkouts interface {
	ResolveHolder(
		repo string,
		branch string,
	) (
		holder worktree.Holder,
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
