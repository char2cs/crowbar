package discard

import "github.com/char2cs/crowbar/extensions/git/internal/guest"

func (s *Service) discardAction(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	values, err := decodeValues[discardValues](raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	err = s.Discard(Request{
		Space:      call.SpaceID,
		Key:        ownedKey(call),
		Consent:    Consent(call.Consent),
		RetryState: call.RetryState,
		DropBranch: values.DropBranch,
	})
	if err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	return guest.ActionResult{}, nil
}
