package push

import (
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/internal/listing"
)

type Syncer interface {
	Sync(
		space string,
		checkout listing.Checkout,
	) error
}

func New(deps Deps) Syncer {
	return &pusher{deps: deps, pushed: map[slot][]string{}, flagged: map[slot]struct{}{}}
}
