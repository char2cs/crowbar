package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) Actions() map[string]guest.ActionFunc {
	return map[string]guest.ActionFunc{
		ActionLock:   s.lockAction,
		ActionUnlock: s.unlockAction,
	}
}
