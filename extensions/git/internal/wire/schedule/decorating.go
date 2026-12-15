package schedule

import "github.com/char2cs/crowbar/extensions/git/internal/decorate"

type Decorating interface {
	Chips(
		checkout decorate.Checkout,
		threads []string,
	) error
	Release(thread string) error
}
