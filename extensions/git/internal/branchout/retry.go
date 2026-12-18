package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func (s *Service) Retry(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	values, err := decodeCutValues(raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	return answer.ActionResult{}, s.schedule(call, values.Branch)
}
