package operationport

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

func BoundCall(
	ctx context.Context,
) (
	call model.Context,
	err error,
) {
	call, found := bound.Bound(ctx)
	if !found {
		return model.Context{}, fault.Failed{Reason: bound.NoCallContext}
	}
	return call, nil
}
