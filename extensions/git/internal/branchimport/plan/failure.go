package plan

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/action"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	NeedsApprovalReason = "needs approval"
	ReasonHeldOutside   = "held outside this Space"
	ReasonHeldManaged   = "branch is checked out in another Crowbar workspace"
	ReasonHeldAt        = "branch %s is checked out at %s"
	reasonExists        = "branch %s already exists"
	RetryAction         = "git.retry"
	DetachAction        = "git.detach"
)

type Failure struct {
	Reason  string
	Actions []string
	Err     error
}

func Refusal(
	reason string,
	actions ...string,
) Failure {
	return Failure{Reason: reason, Actions: actions, Err: problem.Failed(reason)}
}

func ReasonOf(
	cause error,
	branch string,
) string {
	var exists *worktree.BranchExistsError
	if errors.As(cause, &exists) {
		return fmt.Sprintf(reasonExists, branch)
	}
	return cause.Error()
}

func IsRepair(state action.State) bool {
	return state.ID == RetryAction || state.ID == DetachAction
}
