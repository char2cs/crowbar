package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/strategy"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/reparent"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/run"
)

type service struct {
	committer  commit.Runner
	merger     combine.Merger
	reparenter reparent.Runner
	retrier    retry.Retrier
	strategist strategy.Strategist
}

func New(deps lifecycle.Deps) Integrator {
	session := run.New(deps)
	return &service{
		committer:  commit.New(session),
		merger:     combine.New(session),
		reparenter: reparent.New(session),
		retrier:    retry.New(session),
		strategist: strategy.New(session),
	}
}

func (s *service) Merge(req combine.MergeRequest) (
	result combine.MergeResult,
	err error,
) {
	return s.merger.Merge(req)
}

func (s *service) Reparent(req reparent.Request) (
	result reparent.Result,
	err error,
) {
	return s.reparenter.Reparent(req)
}
