package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type Checker interface {
	Check(
		owner string,
		operation lock.Operation,
	) error
}
