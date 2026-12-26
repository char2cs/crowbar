package checkout

import (
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type Source interface {
	Create(
		repo string,
		path string,
		branch string,
		parent checkout.Parent,
	) (
		added checkout.Added,
		err error,
	)
	AddBranch(
		repo string,
		path string,
		branch string,
		start string,
	) (
		added checkout.Added,
		err error,
	)
	AddExisting(
		repo string,
		path string,
		branch string,
	) (
		added checkout.Added,
		err error,
	)
	ResolveHolder(
		repo string,
		branch string,
	) (
		holder checkout.Holder,
		err error,
	)
}
