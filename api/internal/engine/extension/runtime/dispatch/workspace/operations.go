package workspace

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ctxOperations struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxOperations) Start(
	ctx context.Context,
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	result wit.Result[wit.OperationsOperation, wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Operations.Start(ctx, kind, label, folder, thread)
}
