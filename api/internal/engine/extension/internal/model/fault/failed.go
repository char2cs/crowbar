package fault

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrFailed = problem.New(problem.Internal, "failed")

type Failed struct {
	Reason string
	Cause  error
}

func (e Failed) Error() string { return ErrFailed.Error() + ": " + e.Reason }

func (e Failed) Unwrap() []error {
	if e.Cause == nil {
		return []error{ErrFailed}
	}
	return []error{ErrFailed, e.Cause}
}
