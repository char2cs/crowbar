package operation

import (
	hostoperation "github.com/char2cs/crowbar/extensions/git/internal/host/operation"
)

type Starter interface {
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
