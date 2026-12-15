package folder

import "github.com/char2cs/crowbar/extensions/git/internal/decorate"

type Decorations interface {
	Refresh(
		checkout decorate.Checkout,
		threads []string,
	) error
}
