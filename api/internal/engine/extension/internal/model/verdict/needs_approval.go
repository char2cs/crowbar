package verdict

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrNeedsApproval = problem.New(problem.Forbidden, "needs approval")

type needsApproval struct {
	grant string
}

func RequireApproval(
	grant string,
) Denial {
	return needsApproval{grant: grant}
}

func (e needsApproval) Error() string { return ErrNeedsApproval.Error() + ": " + e.grant }

func (e needsApproval) Unwrap() error { return ErrNeedsApproval }

func (e needsApproval) Detail() string { return e.grant }
