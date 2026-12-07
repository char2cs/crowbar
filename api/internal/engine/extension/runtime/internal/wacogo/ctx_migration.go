package wacogo

import "context"

type ctxMigration struct{ resolve func(context.Context) Imports }

func (dispatch ctxMigration) Handoff(
	ctx context.Context,
) (
	result Result[[]Tuple2[string, []uint8], Error],
	err error,
) {
	return dispatch.resolve(ctx).Migration.Handoff(ctx)
}
