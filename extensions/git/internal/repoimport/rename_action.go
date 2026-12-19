package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) renameAction(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	values, err := decodeValues[renameValues](raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	if err = s.Rename(call.SpaceID, call.FolderKey, values.Name); err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	return guest.ActionResult{}, nil
}
