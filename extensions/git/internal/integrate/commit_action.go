package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) commitAction(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	values, err := decodeValues[commitValues](raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	err = s.Commit(CommitRequest{
		Space:   call.SpaceID,
		Key:     ownedKey(call),
		Chosen:  values.Paths,
		Subject: values.Message,
	})
	if err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	return guest.ActionResult{}, nil
}
