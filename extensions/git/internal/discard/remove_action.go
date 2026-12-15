package discard

import "github.com/char2cs/crowbar/extensions/git/internal/guest"

func (s *Service) removeAction(
	call guest.Call,
	_ string,
) (
	result guest.ActionResult,
	err error,
) {
	return removal(call, s.Remove)
}

func (s *Service) removeDoneAction(
	call guest.Call,
	_ string,
) (
	result guest.ActionResult,
	err error,
) {
	return removal(call, s.RemoveDone)
}

func removal(
	call guest.Call,
	run func(RepoRequest) error,
) (
	result guest.ActionResult,
	err error,
) {
	err = run(RepoRequest{
		Space:   call.SpaceID,
		Key:     ownedKey(call),
		Consent: Consent(call.Consent),
	})
	if err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	return guest.ActionResult{}, nil
}
