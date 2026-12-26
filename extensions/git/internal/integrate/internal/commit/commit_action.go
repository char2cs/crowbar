package commit

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/input"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
)

func (s *committer) CommitAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := input.DecodeValues[commitValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	err = s.Commit(Request{
		Space:   call.SpaceID,
		Key:     input.OwnedKey(call),
		Chosen:  values.Paths,
		Skipped: values.Skipped,
		Subject: values.Message,
	})
	if err != nil {
		return answer.ActionResult{}, refuse.ActionError(err)
	}
	return answer.ActionResult{}, nil
}
