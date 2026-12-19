package strategy

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
)

type Strategist interface {
	SetMergeStrategy(
		key string,
		strategy scope.Strategy,
	) error
	StrategyAction(
		call invocation.Call,
		raw string,
	) (
		result answer.ActionResult,
		err error,
	)
}

type strategist struct {
	session *lifecycle.Session
}

func New(session *lifecycle.Session) Strategist {
	return &strategist{session: session}
}
