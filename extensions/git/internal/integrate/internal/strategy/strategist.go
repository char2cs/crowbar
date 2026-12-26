package strategy

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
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
