package rename

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/input"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
)

func (s *Renamer) RenameAction(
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
