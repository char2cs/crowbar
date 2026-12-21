package repo

import (
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

type Strategies interface {
	Strategy(owner string) (
		strategy scope.Strategy,
		err error,
	)
	SetStrategy(
		owner string,
		strategy scope.Strategy,
	) error
}
