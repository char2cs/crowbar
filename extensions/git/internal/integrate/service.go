package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/reparent"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/strategy"
)

type Service struct {
	committer  *commit.Committer
	merger     *combine.Merger
	reparenter *reparent.Reparenter
	retrier    *retry.Retrier
	strategist *strategy.Strategist
}

func New(deps Deps) *Service {
	session := lifecycle.NewSession(deps)
	return &Service{
		committer:  commit.New(session),
		merger:     combine.New(session),
		reparenter: reparent.New(session),
		retrier:    retry.New(session),
		strategist: strategy.New(session),
	}
}

func (s *Service) Merge(req MergeRequest) (
	result MergeResult,
	err error,
) {
	return s.merger.Merge(req)
}

func (s *Service) Reparent(req ReparentRequest) (
	result ReparentResult,
	err error,
) {
	return s.reparenter.Reparent(req)
}
