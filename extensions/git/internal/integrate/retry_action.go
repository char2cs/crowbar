package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) retryAction(
	call guest.Call,
	_ string,
) (
	result guest.ActionResult,
	err error,
) {
	if call.RetryOf == "" {
		return guest.ActionResult{}, guest.Invalid(retryNeedsFolder)
	}
	err = s.Retry(RetryRequest{
		Space:          call.SpaceID,
		Key:            call.RetryOf,
		RetryState:     call.RetryState,
		IdempotencyKey: call.IdempotencyKey,
	})
	if err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	return guest.ActionResult{}, nil
}
