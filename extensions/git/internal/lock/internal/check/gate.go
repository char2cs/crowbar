package check

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

type Gate interface {
	Check(
		owner string,
		operation scope.Operation,
	) error
}
