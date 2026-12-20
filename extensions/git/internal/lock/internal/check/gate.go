package check

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
)

type Gate interface {
	Check(
		owner string,
		operation scope.Operation,
	) error
}
