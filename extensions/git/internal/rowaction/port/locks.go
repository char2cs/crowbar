package port

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

type Locks interface {
	Check(
		owner string,
		operation scope.Operation,
	) error
}
