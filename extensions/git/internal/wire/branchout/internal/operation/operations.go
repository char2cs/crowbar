package operation

import (
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
)

type Operations interface {
	Start(
		kind string,
		label string,
		folder *string,
		thread *string,
	) (
		operation *hostoperation.Operation,
		err error,
	)
}
