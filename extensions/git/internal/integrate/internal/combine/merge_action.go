package combine

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/strategy"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/value"
)

func (s *Merger) MergeAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := value.DecodeValues[strategy.Values](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	merged, err := s.Merge(MergeRequest{
		Space:          call.SpaceID,
		Key:            value.OwnedKey(call),
		Strategy:       values.Strategy,
		IdempotencyKey: call.IdempotencyKey,
	})
	if err != nil {
		return answer.ActionResult{}, refuse.ActionError(err)
	}
	encoded, err := value.EncodeValue(mergeReply{ConflictsPending: merged.ConflictsPending})
	if err != nil {
		return answer.ActionResult{}, err
	}
	return answer.ActionResult{Value: encoded}, nil
}
