package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/reparent"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/retry"
)

const (
	ActionMerge    = combine.MergeKind
	ActionCommit   = "git.commit"
	ActionStrategy = "git.set-merge-strategy"
	ActionReparent = reparent.Kind
)

func (s *Service) Actions() (
	routes map[string]route.ActionFunc,
	retry retry.Func,
) {
	routes = map[string]route.ActionFunc{
		ActionMerge:    s.MergeAction,
		ActionCommit:   s.CommitAction,
		ActionStrategy: s.StrategyAction,
		ActionReparent: s.ReparentAction,
	}
	return routes, s.RetryAction
}
