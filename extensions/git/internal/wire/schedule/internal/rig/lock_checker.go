package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
)

type lockChecker struct {
	Refused map[string]bool
	Failure error
}

func (c lockChecker) Check(
	owner string,
	operation lock.Operation,
) error {
	if c.Failure != nil {
		return c.Failure
	}
	if c.Refused[owner] {
		return lock.RefusedError{Operation: operation, Reason: "locked"}
	}
	return nil
}
