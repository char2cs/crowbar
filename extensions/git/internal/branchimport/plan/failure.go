package plan

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/wording"
	fault "github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"

	"github.com/char2cs/crowbar/extensions/guest/problem"
)

const (
	NeedsApprovalReason = "needs approval"
	reasonExists        = "branch %s already exists"
	RetryAction         = "git.retry"
	DetachAction        = "git.detach"
)

type Failure struct {
	Reason string
	Err    error
}

func Refusal(reason string) Failure {
	return Failure{Reason: reason, Err: problem.Failed(reason)}
}

func ReasonOf(
	cause error,
	branch string,
) string {
	var exists *fault.BranchExistsError
	if errors.As(cause, &exists) {
		return fmt.Sprintf(reasonExists, branch)
	}
	return wording.Readable(cause)
}
