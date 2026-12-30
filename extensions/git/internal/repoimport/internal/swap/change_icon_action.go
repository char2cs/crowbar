package swap

import (
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/input"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
)

func (s *swapper) ChangeIconAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := input.DecodeValues[input.ChangeIconValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	change := emblem.IconChange(values)
	if err = s.ChangeIcon(call.SpaceID, call.FolderKey, change); err != nil {
		return answer.ActionResult{}, reject.ActionError(err)
	}
	return answer.ActionResult{}, nil
}
