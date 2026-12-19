package integrate

import (
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/commit"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/parent"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/reparent"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/retry"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/strategy"
)

type Service struct {
	*commit.Committer
	*combine.Merger
	*reparent.Reparenter
	*retry.Retrier
	*strategy.Strategist
	*parent.Parenter
}

func New(deps lifecycle.Deps) *Service {
	session := lifecycle.NewSession(deps)
	return &Service{
		Committer:  &commit.Committer{Session: session},
		Merger:     &combine.Merger{Session: session},
		Reparenter: &reparent.Reparenter{Session: session},
		Retrier:    &retry.Retrier{Session: session},
		Strategist: &strategy.Strategist{Session: session},
		Parenter:   &parent.Parenter{Session: session},
	}
}
