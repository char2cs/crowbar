package change

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type Strategies interface {
	Strategy(owner string) (
		strategy lock.Strategy,
		err error,
	)
}
