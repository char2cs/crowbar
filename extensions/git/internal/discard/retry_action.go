package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const retryNeedsFolder = "retry needs the folder to repair"

func (s *Service) Retry(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	if call.RetryOf == "" {
		return answer.ActionResult{}, problem.Invalid(retryNeedsFolder)
	}
	values, err := decodeValues[discardValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	err = s.Discard(Request{
		Space:      call.SpaceID,
		Key:        call.RetryOf,
		Consent:    Consent(call.Consent),
		RetryState: call.RetryState,
		DropBranch: values.DropBranch,
	})
	if err != nil {
		return answer.ActionResult{}, actionError(err)
	}
	return answer.ActionResult{}, nil
}
