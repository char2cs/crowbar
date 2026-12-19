package row

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type LockView struct {
	Checker Checker
}

func (v LockView) Locked(owner string) (
	locked bool,
	err error,
) {
	err = v.Checker.Check(owner, lock.Rename)
	var refused lock.RefusedError
	if errors.As(err, &refused) {
		return true, nil
	}
	return false, err
}
