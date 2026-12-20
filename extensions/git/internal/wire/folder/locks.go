package folder

import (
	"errors"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"

	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/repo"
)

type Locks struct {
	checker repo.Checker
}

func NewLocks(checker repo.Checker) Locks {
	return Locks{checker: checker}
}

func (l Locks) Locked(owner string) (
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
