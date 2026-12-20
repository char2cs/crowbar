package ignore

import (
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/push"
)

type Syncer interface {
	Sync(
		space string,
		checkout Checkout,
	) error
}

func New(deps Deps) Syncer {
	return push.New(deps)
}
