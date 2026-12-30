package rename

import (
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/input"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
)

func (s *renamer) RenameAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := input.DecodeValues[input.RenameValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	if err = s.Rename(call.SpaceID, call.FolderKey, values.Name); err != nil {
		return answer.ActionResult{}, reject.ActionError(err)
	}
	return answer.ActionResult{}, nil
}
