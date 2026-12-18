package callhost

import "github.com/char2cs/crowbar/api/internal/domain"

type Settler interface {
	Complete(
		owner domain.ExtensionID,
		id string,
		value []byte,
	) error
	Fail(
		owner domain.ExtensionID,
		id string,
		reason string,
	) error
}
