package strategy

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/value"
)

func (s *strategist) StrategyAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := value.DecodeValues[value.StrategyValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	if err = s.SetMergeStrategy(value.OwnedKey(call), values.Strategy); err != nil {
		return answer.ActionResult{}, refuse.ActionError(err)
	}
	return answer.ActionResult{}, nil
}
