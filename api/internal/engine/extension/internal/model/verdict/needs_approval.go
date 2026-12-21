package verdict

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrNeedsApproval = problem.New(problem.Forbidden, "needs approval")

type NeedsApproval struct {
	Grant string
}

func (e NeedsApproval) Error() string { return ErrNeedsApproval.Error() + ": " + e.Grant }

func (e NeedsApproval) Unwrap() error { return ErrNeedsApproval }

func (e NeedsApproval) denial() {}
