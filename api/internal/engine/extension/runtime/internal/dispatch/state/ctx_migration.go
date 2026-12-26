package state

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type ctxMigration struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxMigration) Handoff(
	ctx context.Context,
) (
	result witabi.Result[[]witabi.Tuple2[string, []uint8], wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Migration.Handoff(ctx)
}
