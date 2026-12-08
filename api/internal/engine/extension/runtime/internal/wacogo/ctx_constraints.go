package wacogo

import "context"

type ctxConstraints struct{ resolve func(context.Context) Imports }

func (dispatch ctxConstraints) Set(
	ctx context.Context,
	target Target,
	rules []Constraint,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Constraints.Set(ctx, target, rules)
}

func (dispatch ctxConstraints) Clear(
	ctx context.Context,
	target Target,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Constraints.Clear(ctx, target)
}
