package contract

import "github.com/char2cs/crowbar/api/internal/domain"

type CallsSettler interface {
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
