package workspace

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witoperations "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/operations"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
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
	result witabi.Result[witoperations.Operation, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Operations.Start(ctx, kind, label, folder, thread)
}
