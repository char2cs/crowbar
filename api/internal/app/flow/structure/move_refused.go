package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrMoveRefused = problem.New(problem.Forbidden, "move refused")

type MoveRefused struct {
	Extension extension.ID
	Reason    string
}

func (e MoveRefused) Error() string {
	return e.Extension.String() + ": " + e.Reason
}

func (e MoveRefused) Unwrap() error {
	return ErrMoveRefused
}
