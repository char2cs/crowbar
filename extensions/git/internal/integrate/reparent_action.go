package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) reparentAction(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	values, err := decodeValues[reparentValues](raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	_, err = s.Reparent(ReparentRequest{
		Space:          call.SpaceID,
		Key:            ownedKey(call),
		ToOwnedKey:     values.ToOwnedKey,
		IdempotencyKey: call.IdempotencyKey,
	})
	if err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	return guest.ActionResult{}, nil
}
