package repo

import (
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type Holders interface {
	ResolveHolder(
		repo string,
		branch string,
	) (
		holder checkout.Holder,
		err error,
	)
}
