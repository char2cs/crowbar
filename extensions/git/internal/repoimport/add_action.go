package repoimport

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) addAction(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	values, err := decodeValues[addValues](raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	_, err = s.Add(Request{Space: call.SpaceID, Path: values.Path, Name: values.Name})
	if err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	return guest.ActionResult{}, nil
}
