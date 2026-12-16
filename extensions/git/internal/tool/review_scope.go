package tool

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const reviewScopeFailed = "review scope: %w"

func (s *Service) Actions() map[string]guest.ActionFunc {
	return map[string]guest.ActionFunc{ActionScope: s.reviewScope}
}

func (s *Service) reviewScope(
	call guest.Call,
	_ string,
) (
	result guest.ActionResult,
	err error,
) {
	scope, err := s.deps.Scopes.Scope(ownerOf(call))
	if err != nil {
		return guest.ActionResult{}, fmt.Errorf(reviewScopeFailed, err)
	}
	encoded, err := json.Marshal(scope)
	if err != nil {
		return guest.ActionResult{}, fmt.Errorf(reviewScopeFailed, err)
	}
	return guest.ActionResult{Value: string(encoded)}, nil
}
