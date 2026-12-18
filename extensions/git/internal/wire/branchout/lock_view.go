package branchout

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type lockView struct {
	checker Checker
}

func (v lockView) Locked(owner string) (
	locked bool,
	err error,
) {
	err = v.checker.Check(owner, scope.Rename)
	var refused veto.RefusedError
	if errors.As(err, &refused) {
		return true, nil
	}
	return false, err
}
