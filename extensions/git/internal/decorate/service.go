package decorate

import (
	decoratecheckout "github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
)

type Service interface {
	Chips(
		checkout decoratecheckout.Checkout,
		threads []string,
	) error
	Release(thread string) error
	Refresh(
		checkout decoratecheckout.Checkout,
		threads []string,
	) error
}
