package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) mergeAction(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	values, err := decodeValues[strategyValues](raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	merged, err := s.Merge(MergeRequest{
		Space:          call.SpaceID,
		Key:            ownedKey(call),
		Strategy:       values.Strategy,
		IdempotencyKey: call.IdempotencyKey,
	})
	if err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	encoded, err := encodeValue(mergeReply{ConflictsPending: merged.ConflictsPending})
	if err != nil {
		return guest.ActionResult{}, err
	}
	return guest.ActionResult{Value: encoded}, nil
}
