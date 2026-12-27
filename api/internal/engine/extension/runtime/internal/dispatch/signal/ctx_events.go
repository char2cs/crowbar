package signal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type ctxEvents struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxEvents) Emit(
	ctx context.Context,
	name string,
	payload string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Events.Emit(ctx, name, payload)
}

func (dispatch ctxEvents) Spread(
	ctx context.Context,
	name string,
	spaceID string,
	folders []string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Events.Spread(ctx, name, spaceID, folders)
}
