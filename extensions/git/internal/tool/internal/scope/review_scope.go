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
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	in, err := invoke.Decode[scopeArgs](raw)
	if err != nil {
		return answer.ActionResult{}, err
	}
	size := invoke.PageSize(in.Limit, invoke.DefaultScopeFiles, invoke.MaxScopeFiles)
	scope, err := s.deps.Scopes.Scope(call.SpaceID, invoke.OwnerOf(call), max(in.Offset, 0), size)
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf(reviewScopeFailed, err)
	}
	encoded, err := codec.EncodeJSON(scope)
	if err != nil {
		return answer.ActionResult{}, fmt.Errorf(reviewScopeFailed, err)
	}
	return answer.ActionResult{Value: string(encoded)}, nil
}
