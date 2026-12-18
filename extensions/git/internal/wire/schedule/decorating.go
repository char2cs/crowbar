package schedule

import (
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
)

type Decorating interface {
	Chips(
		checkout checkout.Checkout,
		threads []string,
	) error
	Release(thread string) error
}
