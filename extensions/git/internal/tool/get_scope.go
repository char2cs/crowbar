package tool

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const scopeFailed = "agenttools: get_review_scope: %w"

func (s *Service) getScope(
	call guest.Call,
	raw string,
) (
	outcome guest.ToolOutcome,
	err error,
) {
	in, err := decode[scopeArgs](raw)
	if err != nil {
		return guest.ToolOutcome{}, err
	}
	scope, err := s.deps.Scopes.Scope(ownerOf(call))
	if err != nil {
		return guest.ToolOutcome{}, fmt.Errorf(scopeFailed, err)
	}
	page := forwardWindow(len(scope.Files), in.Offset, in.Limit, defaultScopeFiles, maxScopeFiles)
	note := forwardNote("changed files", NameScope, page)
	if page.empty() {
		return done(renderScope(scope.Base, nil, nil, page.start, note)), nil
	}
	return done(renderScope(scope.Base, scope.Files[page.start:page.end], scope.Outline, page.start, note)), nil
}
