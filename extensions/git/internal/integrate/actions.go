package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/strategy"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/reparent"
)

func (s *service) Actions() (
	routes map[string]route.ActionFunc,
	retryFunc route.ActionFunc,
) {
	routes = map[string]route.ActionFunc{
		combine.MergeKind: s.merger.MergeAction,
		commit.Kind:       s.committer.CommitAction,
		commit.StageKind:  s.committer.StageAction,
		strategy.Kind:     s.strategist.StrategyAction,
		reparent.Kind:     s.reparenter.ReparentAction,
	}
	return routes, s.retrier.RetryAction
}
