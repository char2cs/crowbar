package toggle

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
)

func (s toggler) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{
		keeper.ActionLock:   s.LockAction,
		keeper.ActionUnlock: s.UnlockAction,
	}
}

func (s toggler) LockAction(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	if err = s.switched(call, s.keeper.Lock); err != nil {
		return answer.ActionResult{}, veto.ActionError(err)
	}
	return answer.ActionResult{}, nil
}

func (s toggler) UnlockAction(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	if err = s.switched(call, s.keeper.Unlock); err != nil {
		return answer.ActionResult{}, veto.ActionError(err)
	}
	return answer.ActionResult{}, nil
}
