package row

import (
	"errors"

	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type locks struct {
	checker Checker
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
