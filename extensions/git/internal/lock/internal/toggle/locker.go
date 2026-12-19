package toggle

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/site"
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

type Switch interface {
	Lock(folder site.Folder) error
	Unlock(folder site.Folder) error
}

type locker struct {
	keeper Switch
}

func New(keeper Switch) Locker {
	return locker{keeper: keeper}
}
