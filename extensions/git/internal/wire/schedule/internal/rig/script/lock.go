package script

import (
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	veto "github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

type Lock struct {
	Refused map[string]bool
	Failure error
}

func (c Lock) Check(
	owner string,
	operation scope.Operation,
) error {
	if c.Failure != nil {
		return c.Failure
	}
	if c.Refused[owner] {
		return veto.RefusedError{Operation: operation, Reason: "locked"}
	}
	return nil
}
