package branchout

import "github.com/char2cs/crowbar/extensions/git/internal/guest"

func (s *Service) Retry(
	call guest.Call,
	raw string,
) (
	result guest.ActionResult,
	err error,
) {
	values, err := decodeCutValues(raw)
	if err != nil {
		return guest.ActionResult{}, err
	}
	return guest.ActionResult{}, s.schedule(call, values.Branch)
}
