package port

import (
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type Checkouts interface {
	ResolveHolder(
		repo string,
		branch string,
	) (
		holder checkout.Holder,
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
}
