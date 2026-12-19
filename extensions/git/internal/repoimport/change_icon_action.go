package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) changeIconAction(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	values, err := decodeValues[changeIconValues](raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	change := IconChange(values)
	if err = s.ChangeIcon(call.SpaceID, call.FolderKey, change); err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	return guest.ActionResult{}, nil
}
