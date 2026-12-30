package toggle

import (
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/route"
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
