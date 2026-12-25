package repo

import (
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type Lister interface {
	List(repo string) (
		entries []checkout.Entry,
		err error,
	)
	Spelled(
		repo string,
		root string,
		path string,
	) (
		spelled string,
		err error,
	)
}
