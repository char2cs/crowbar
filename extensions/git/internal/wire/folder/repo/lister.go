package repo

import (
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type Lister interface {
	List(repo string) (
		entries []checkout.Entry,
		err error,
	)
}
