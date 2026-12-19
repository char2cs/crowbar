package folder

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/folder/internal/repo"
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
	err = l.checker.Check(owner, lock.Rename)
	var refused lock.RefusedError
	if errors.As(err, &refused) {
		return true, nil
	}
	return false, err
}
