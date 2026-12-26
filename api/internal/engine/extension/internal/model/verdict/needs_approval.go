package verdict

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrNeedsApproval = problem.New(problem.NeedsApproval, "needs approval")

type needsApproval struct {
	extension string
	grant     string
}

func RequireApproval(
	extension string,
	grant string,
) Denial {
	return needsApproval{extension: extension, grant: grant}
}

func (e needsApproval) Error() string { return ErrNeedsApproval.Error() + ": " + e.grant }

func (e needsApproval) Unwrap() error {
	named := map[string]any{problem.ExtensionDataKey: e.extension}
	return &problem.Error{Code: problem.NeedsApproval, Data: named, Err: ErrNeedsApproval}
}

func (e needsApproval) Detail() string { return e.grant }
