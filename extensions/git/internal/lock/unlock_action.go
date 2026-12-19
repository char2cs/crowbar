package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) unlockAction(
	call guest.Call,
	_ string,
) (
	result guest.ActionResult,
	err error,
) {
	target, err := callFolder(call)
	if err != nil {
		return guest.ActionResult{}, err
	}
	if err = s.Unlock(target); err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	return guest.ActionResult{}, nil
}
