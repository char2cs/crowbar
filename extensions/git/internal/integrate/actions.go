package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/reparent"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/strategy"
)

func (s *service) Actions() (
	routes map[string]route.ActionFunc,
	retryFunc retry.Func,
) {
	routes = map[string]route.ActionFunc{
		combine.MergeKind: s.merger.MergeAction,
		commit.Kind:       s.committer.CommitAction,
		strategy.Kind:     s.strategist.StrategyAction,
		reparent.Kind:     s.reparenter.ReparentAction,
	}
	return routes, s.retrier.RetryAction
}
