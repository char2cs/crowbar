package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/reparent"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/strategy"
)

type service struct {
	committer  commit.Runner
	merger     combine.Merger
	reparenter reparent.Runner
	retrier    retry.Retrier
	strategist strategy.Strategist
}

func New(deps Deps) Integrator {
	session := lifecycle.NewSession(deps)
	return &service{
		committer:  commit.New(session),
		merger:     combine.New(session),
		reparenter: reparent.New(session),
		retrier:    retry.New(session),
		strategist: strategy.New(session),
	}
}

func (s *service) Merge(req MergeRequest) (
	result MergeResult,
	err error,
) {
	return s.merger.Merge(req)
}

func (s *service) Reparent(req ReparentRequest) (
	result ReparentResult,
	err error,
) {
	return s.reparenter.Reparent(req)
}
