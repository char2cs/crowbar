package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
)

type Ignores interface {
	Sync(
		space string,
		checkout listing.Checkout,
	) error
}
