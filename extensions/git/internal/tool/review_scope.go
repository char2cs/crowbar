package tool

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const reviewScopeFailed = "review scope: %w"

func (s *Service) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{ActionScope: s.reviewScope}
}

func (s *Service) reviewScope(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	scope, err := s.deps.Scopes.Scope(ownerOf(call))
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf(reviewScopeFailed, err)
	}
	encoded, err := codec.EncodeJSON(scope)
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf(reviewScopeFailed, err)
	}
	return answer.ActionResult{Value: string(encoded)}, nil
}
