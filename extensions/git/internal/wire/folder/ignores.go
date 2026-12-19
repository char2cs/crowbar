package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
)

type Ignores interface {
	Sync(
		space string,
		checkout ignore.Checkout,
	) error
}
