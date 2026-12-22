package ignore

import (
	listing "github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
)

type Syncer interface {
	Sync(
		space string,
		checkout listing.Checkout,
	) error
}
