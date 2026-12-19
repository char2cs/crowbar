package entry

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrUnknown = problem.New(problem.NotFound, "unknown grant")

type Unknown struct {
	ID string
}

func (e Unknown) Error() string { return ErrUnknown.Error() + ": " + e.ID }

func (e Unknown) Unwrap() error { return ErrUnknown }
