package lineage

import (
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type Worktrees interface {
	Create(
		repo string,
		path string,
		branch string,
		parent Parent,
	) error
	AddBranch(
		repo string,
		path string,
		branch string,
		start string,
	) error
	AddExisting(
		repo string,
		path string,
		branch string,
	) error
	ResolveHolder(
		repo string,
		branch string,
	) (
		holder checkout.Holder,
		err error,
	)
}
