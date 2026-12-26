package repo

import (
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type Checkouts interface {
	Create(
		repo string,
		path string,
		branch string,
		parent checkout.Parent,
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
}
