package fault

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrNotFound = problem.New(problem.NotFound, "not found")

type NotFound struct {
	What string
}

func (e NotFound) Error() string { return ErrNotFound.Error() + ": " + e.What }

func (e NotFound) Unwrap() error { return ErrNotFound }
