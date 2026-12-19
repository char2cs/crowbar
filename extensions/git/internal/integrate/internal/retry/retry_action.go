package retry

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
)

const retryNeedsFolder = "retry needs the folder to repair"

func (s *Retrier) RetryAction(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	if call.RetryOf == "" {
		return answer.ActionResult{}, problem.Invalid(retryNeedsFolder)
	}
	err = s.Retry(Request{
		Space:          call.SpaceID,
		Key:            call.RetryOf,
		RetryState:     call.RetryState,
		IdempotencyKey: call.IdempotencyKey,
	})
	if err != nil {
		return answer.ActionResult{}, refuse.ActionError(err)
	}
	return answer.ActionResult{}, nil
}
