package plan

import (
	"errors"
	"fmt"

	action "github.com/char2cs/crowbar/extensions/git/internal/lock/action"
	fault "github.com/char2cs/crowbar/extensions/git/internal/worktree/fault"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	NeedsApprovalReason = "needs approval"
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
	var exists *fault.BranchExistsError
	if errors.As(cause, &exists) {
		return fmt.Sprintf(reasonExists, branch)
	}
	return cause.Error()
}

func IsRepair(state action.State) bool {
	return state.ID == RetryAction || state.ID == DetachAction
}
