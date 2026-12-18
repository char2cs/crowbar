package state

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
)

type ctxMigration struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxMigration) Handoff(
	ctx context.Context,
) (
	result wit.Result[[]wit.Tuple2[string, []uint8], wit.Error],
	err error,
) {
	return dispatch.resolve(ctx).Migration.Handoff(ctx)
}
