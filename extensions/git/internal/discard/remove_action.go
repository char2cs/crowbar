package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func (s *Service) removeAction(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	return removal(call, s.Remove)
}

func (s *Service) removeDoneAction(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	return removal(call, s.RemoveDone)
}

func removal(
	call invocation.Call,
	run func(RepoRequest) error,
) (
	result answer.ActionResult,
	err error,
) {
	err = run(RepoRequest{
		Space:   call.SpaceID,
		Key:     ownedKey(call),
		Consent: Consent(call.Consent),
	})
	if err != nil {
		return answer.ActionResult{}, actionError(err)
	}
	return answer.ActionResult{}, nil
}
