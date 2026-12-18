package swap

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/input"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/reject"
)

func (s *IconChanger) ChangeIconAction(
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
