package scope

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/invoke"
	"github.com/char2cs/crowbar/extensions/git/internal/tool/internal/render"
)

const scopeFailed = "agenttools: get_review_scope: %w"

func (s *Scoper) Tool(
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
	scope, err := s.deps.Scopes.Scope(invoke.OwnerOf(call))
	if err != nil {
		return answer.ToolOutcome{}, fmt.Errorf(scopeFailed, err)
	}
	page := invoke.ForwardWindow(len(scope.Files), in.Offset, in.Limit, invoke.DefaultScopeFiles, invoke.MaxScopeFiles)
	note := invoke.ForwardNote("changed files", invoke.NameScope, page)
	if page.Empty() {
		return invoke.Done(render.RenderScope(scope.Base, nil, nil, page.Start, note)), nil
	}
	return invoke.Done(render.RenderScope(scope.Base, scope.Files[page.Start:page.End], scope.Outline, page.Start, note)), nil
}
