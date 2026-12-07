package wacogo

import "context"

type ctxOperations struct{ resolve func(context.Context) Imports }

func (dispatch ctxOperations) Start(
	ctx context.Context,
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	result Result[OperationsOperation, Error],
	err error,
) {
	return dispatch.resolve(ctx).Operations.Start(ctx, kind, label, folder, thread)
}
