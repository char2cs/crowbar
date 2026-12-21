package signal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type ctxConstraints struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxConstraints) Set(
	ctx context.Context,
	target wittypes.Target,
	rules []wittypes.Constraint,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Constraints.Set(ctx, target, rules)
}

func (dispatch ctxConstraints) Clear(
	ctx context.Context,
	target wittypes.Target,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Constraints.Clear(ctx, target)
}
