package adopt

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/input"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
)

func (s *adopter) AddAction(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := input.DecodeValues[input.AddValues](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	_, err = s.Add(locale.Request{Space: call.SpaceID, Path: values.Path, Name: values.Name})
	if err != nil {
		return answer.ActionResult{}, reject.ActionError(err)
	}
	return answer.ActionResult{}, nil
}
