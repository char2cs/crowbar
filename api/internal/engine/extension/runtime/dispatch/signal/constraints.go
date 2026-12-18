package signal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ctxConstraints struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxConstraints) Set(
	ctx context.Context,
	target wit.Target,
	rules []wit.Constraint,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Constraints.Set(ctx, target, rules)
}

func (dispatch ctxConstraints) Clear(
	ctx context.Context,
	target wit.Target,
) (
	result wit.Result[wit.Unit, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Constraints.Clear(ctx, target)
}
