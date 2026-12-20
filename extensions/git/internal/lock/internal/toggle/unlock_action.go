package toggle

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/site"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

func (s toggler) UnlockAction(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	target, err := site.CallFolder(call)
	if err != nil {
		return answer.ActionResult{}, err
	}
	if err = s.keeper.Unlock(target); err != nil {
		return answer.ActionResult{}, veto.ActionError(err)
	}
	return answer.ActionResult{}, nil
}
