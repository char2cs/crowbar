package scope

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/render"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/invoke"
)

const scopeFailed = "agenttools: get_review_scope: %w"

func (s *Scope) Tool(
	call invocation.Call,
	raw string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	in, err := invoke.Decode[scopeArgs](raw)
	if err != nil {
		return answer.ToolOutcome{}, err
	}
	size := invoke.PageSize(in.Limit, invoke.DefaultScopeFiles, invoke.MaxScopeFiles)
	scope, err := s.deps.Scopes.Scope(call.SpaceID, invoke.OwnerOf(call), max(in.Offset, 0), size)
	if err != nil {
		return answer.ToolOutcome{}, fmt.Errorf(scopeFailed, err)
	}
	page := invoke.ForwardWindow(scope.Total, in.Offset, len(scope.Files))
	note := invoke.ForwardNote("changed files", invoke.NameScope, page)
	return invoke.Done(render.Scope(scope.Base, scope.Files, scope.Outline, page.Start, note)), nil
}
