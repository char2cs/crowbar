package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func (s *Service) strategyAction(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	values, err := decodeValues[strategyValues](raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	if err = s.SetMergeStrategy(ownedKey(call), values.Strategy); err != nil {
		return guest.ActionResult{}, actionError(err)
	}
	return guest.ActionResult{}, nil
}
