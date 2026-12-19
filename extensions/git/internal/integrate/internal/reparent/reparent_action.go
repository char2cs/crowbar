package reparent

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/value"
)

func (s *Reparenter) ReparentAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := value.DecodeValues[reparentValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	_, err = s.Reparent(Request{
		Space:          call.SpaceID,
		Key:            value.OwnedKey(call),
		ToOwnedKey:     values.ToOwnedKey,
		IdempotencyKey: call.IdempotencyKey,
	})
	if err != nil {
		return answer.ActionResult{}, refuse.ActionError(err)
	}
	return answer.ActionResult{}, nil
}
