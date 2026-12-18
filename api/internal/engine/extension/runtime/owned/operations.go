package owned

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ownedOperations struct {
	wit.Operations
	owner *handleSet
}

func (operations ownedOperations) Start(
	ctx context.Context,
	kind string,
	label string,
	folder *string,
	thread *string,
) (
	result wit.Result[wit.OperationsOperation, wit.Error],
	err error,
) {
	result, err = operations.Operations.Start(ctx, kind, label, folder, thread)
	if err != nil || result.Failed {
		return result, err
	}
	operation := &ownedOperation{OperationsOperation: result.Ok, owner: operations.owner}
	operations.owner.track(operation)
	result.Ok = operation
	return result, nil
}
