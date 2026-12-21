package veto

import (
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

type RefusedError struct {
	Operation scope.Operation
	Reason    string
}

func (e RefusedError) Error() string {
	return e.Reason
}
