package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/parent"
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
	parenter   *parent.Parenter
}

func New(deps Deps) *Service {
	session := lifecycle.NewSession(deps)
	return &Service{
		committer:  &commit.Committer{Session: session},
		merger:     &combine.Merger{Session: session},
		reparenter: &reparent.Reparenter{Session: session},
		retrier:    &retry.Retrier{Session: session},
		strategist: &strategy.Strategist{Session: session},
		parenter:   &parent.Parenter{Session: session},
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
