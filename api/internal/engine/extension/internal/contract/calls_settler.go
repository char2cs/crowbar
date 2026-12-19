package contract

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type CallsSettler interface {
	Complete(
		owner extension.ID,
		id string,
		value []byte,
	) error
	Fail(
		owner extension.ID,
		id string,
		reason string,
	) error
}
