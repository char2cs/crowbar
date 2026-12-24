package refresh

import (
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
)

type Decorations interface {
	Refresh(
		checkout checkout.Checkout,
		threads []string,
	) error
	Release(thread string) error
}
