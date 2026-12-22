package fault

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrFailed = problem.New(problem.Internal, "failed")

type Failed struct {
	Reason string
}

func (e Failed) Error() string { return ErrFailed.Error() + ": " + e.Reason }

func (e Failed) Unwrap() error { return ErrFailed }
