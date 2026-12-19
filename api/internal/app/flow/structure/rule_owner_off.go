package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrOwnerOff = problem.New(problem.Unavailable, "extension is off")

type RuleOwnerOff struct {
	Extension extension.ID
}

func (e RuleOwnerOff) Error() string {
	return e.Extension.String() + " is off"
}

func (e RuleOwnerOff) Unwrap() error {
	return ErrOwnerOff
}
