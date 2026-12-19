package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/reparent"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/retry"
)

const (
	ActionMerge    = combine.MergeKind
	ActionCommit   = "git.commit"
	ActionStrategy = "git.set-merge-strategy"
	ActionReparent = reparent.Kind
)

func (s *Service) Actions() (
	routes map[string]route.ActionFunc,
	retryFunc retry.Func,
) {
	routes = map[string]route.ActionFunc{
		ActionMerge:    s.merger.MergeAction,
		ActionCommit:   s.committer.CommitAction,
		ActionStrategy: s.strategist.StrategyAction,
		ActionReparent: s.reparenter.ReparentAction,
	}
	return routes, s.retrier.RetryAction
}
