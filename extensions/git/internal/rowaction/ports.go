package rowaction

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type Store interface {
	Set(
		folder string,
		items []State,
	) error
}

type Locks interface {
	Check(
		owner string,
		operation scope.Operation,
	) error
}

type Holders interface {
	ResolveHolder(
		repo string,
		branch string,
	) (
		holder checkout.Holder,
		err error,
	)
}

type Spaces interface {
	Root(space string) (
		root string,
		err error,
	)
}

type Logger interface {
	Warn(message string)
}
