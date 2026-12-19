package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type Strategies interface {
	Strategy(owner string) (
		strategy lock.Strategy,
		err error,
	)
	SetStrategy(
		owner string,
		strategy lock.Strategy,
	) error
}
