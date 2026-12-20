package ignore

import (
	listing "github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/push"
)

type Syncer interface {
	Sync(
		space string,
		checkout listing.Checkout,
	) error
}

func New(deps push.Deps) Syncer {
	return push.New(deps)
}
