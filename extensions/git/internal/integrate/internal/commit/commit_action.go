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
	return answer.ActionResult{}, act(call, raw, s.Commit)
}

func (s *committer) StageAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	return answer.ActionResult{}, act(call, raw, s.Stage)
}

func act(
	call invocation.Call,
	raw string,
	do func(req Request) error,
) error {
	values, err := input.DecodeValues[commitValues](raw)
	if err != nil {
		return err
	}
	err = do(Request{
		Space:   call.SpaceID,
		Key:     input.OwnedKey(call),
		Chosen:  values.Paths,
		Skipped: values.Skipped,
		Subject: values.Message,
	})
	if err != nil {
		return refuse.ActionError(err)
	}
	return nil
}
