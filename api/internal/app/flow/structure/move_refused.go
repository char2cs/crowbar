package structure

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrMoveRefused = problem.New(problem.Forbidden, "move refused")

type MoveRefused struct {
	Extension domain.ExtensionID
	Reason    string
}

func (e MoveRefused) Error() string {
	return e.Extension.String() + ": " + e.Reason
}

func (e MoveRefused) Unwrap() error {
	return ErrMoveRefused
}
