package discard

import "github.com/char2cs/crowbar/extensions/git/internal/guest"

const retryNeedsFolder = "retry needs the folder to repair"

func (s *Service) Retry(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	if call.RetryOf == "" {
		return guest.ActionResult{}, guest.Invalid(retryNeedsFolder)
	}
	values, err := decodeValues[discardValues](raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	err = s.Discard(Request{
		Space:      call.SpaceID,
		Key:        call.RetryOf,
		Consent:    Consent(call.Consent),
		RetryState: call.RetryState,
		DropBranch: values.DropBranch,
	})
	if err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	return guest.ActionResult{}, nil
}
