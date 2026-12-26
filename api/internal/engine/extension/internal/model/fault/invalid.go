package fault

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrInvalid = problem.New(problem.InvalidArgument, "invalid")

type Invalid struct {
	Reason string
}

func (e Invalid) Error() string { return ErrInvalid.Error() + ": " + e.Reason }

func (e Invalid) Unwrap() error { return ErrInvalid }
