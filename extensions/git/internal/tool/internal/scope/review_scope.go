package scope

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/codec"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/invoke"
)

const reviewScopeFailed = "review scope: %w"

func (s *Scope) Action(
	call invocation.Call,
	_ string,
) (
	result answer.ActionResult,
	err error,
) {
	scope, err := s.deps.Scopes.Scope(call.SpaceID, invoke.OwnerOf(call))
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf(reviewScopeFailed, err)
	}
	encoded, err := codec.EncodeJSON(scope)
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf(reviewScopeFailed, err)
	}
	return answer.ActionResult{Value: string(encoded)}, nil
}
