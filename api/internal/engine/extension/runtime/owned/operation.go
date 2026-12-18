package owned

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ownedOperation struct {
	wit.OperationsOperation
	owner *handleSet
}

func (operation *ownedOperation) Drop(ctx context.Context) (err error) {
	operation.owner.forget(operation)
	return operation.OperationsOperation.Drop(ctx)
}

func (operation *ownedOperation) release(ctx context.Context) (err error) {
	return operation.OperationsOperation.Drop(ctx)
}
