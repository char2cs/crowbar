package commit

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/value"
)

func (s *Committer) CommitAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := value.DecodeValues[commitValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	err = s.Commit(Request{
		Space:   call.SpaceID,
		Key:     value.OwnedKey(call),
		Chosen:  values.Paths,
		Subject: values.Message,
	})
	if err != nil {
		return answer.ActionResult{}, refuse.ActionError(err)
	}
	return answer.ActionResult{}, nil
}
