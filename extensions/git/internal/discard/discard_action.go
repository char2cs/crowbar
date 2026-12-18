package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func (s *Service) discardAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := decodeValues[discardValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	err = s.Discard(Request{
		Space:      call.SpaceID,
		Key:        ownedKey(call),
		Consent:    Consent(call.Consent),
		RetryState: call.RetryState,
		DropBranch: values.DropBranch,
	})
	if err != nil {
		return answer.ActionResult{}, actionError(err)
	}
	return answer.ActionResult{}, nil
}
