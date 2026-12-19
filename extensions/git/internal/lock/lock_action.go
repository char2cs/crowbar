package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) lockAction(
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
	if err = s.Lock(target); err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	return guest.ActionResult{}, nil
}
