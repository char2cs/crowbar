package toggle

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

type Locker interface {
	Actions() map[string]route.ActionFunc
	LockAction(
		call invocation.Call,
		values string,
	) (
		result answer.ActionResult,
		err error,
	)
	UnlockAction(
		call invocation.Call,
		values string,
	) (
		result answer.ActionResult,
		err error,
	)
}

func New(keeper Switch) Locker {
	return toggler{keeper: keeper}
}
