package wire

import (
	"errors"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type Checker interface {
	Check(
		owner string,
		operation scope.Operation,
	) error
}

type Locks interface {
	Locked(owner string) (
		locked bool,
		err error,
	)
}

type locks struct {
	checker Checker
}

func NewLocks(checker Checker) Locks {
	return locks{checker: checker}
}

func (l locks) Locked(owner string) (
	locked bool,
	err error,
) {
	err = l.checker.Check(owner, scope.Rename)
	var refused veto.RefusedError
	if errors.As(err, &refused) {
		return true, nil
	}
	return false, err
}
