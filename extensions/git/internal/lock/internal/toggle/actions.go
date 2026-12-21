package toggle

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
)

func (s toggler) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{
		keeper.ActionLock:   s.LockAction,
		keeper.ActionUnlock: s.UnlockAction,
	}
}

func New(keeper Switch) Locker {
	return toggler{keeper: keeper}
}
