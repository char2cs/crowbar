package strategy

import (
	scope "github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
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
