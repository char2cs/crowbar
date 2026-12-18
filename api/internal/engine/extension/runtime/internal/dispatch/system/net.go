package system

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witnet "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/net"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type ctxNet struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxNet) Fetch(
	ctx context.Context,
	req witnet.Request,
) (
	result witabi.Result[witnet.Response, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Net.Fetch(ctx, req)
}
