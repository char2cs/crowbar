package signal

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type ctxCalls struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxCalls) Pending(
	ctx context.Context,
	timeoutMs uint64,
	onTimeout wittypes.ToolResult,
	topic string,
) (
	result string,
	err error,
) {
	return dispatch.resolve(ctx).Calls.Pending(ctx, timeoutMs, onTimeout, topic)
}

func (dispatch ctxCalls) Complete(
	ctx context.Context,
	waitId string,
	value wittypes.ToolResult,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Calls.Complete(ctx, waitId, value)
}

func (dispatch ctxCalls) List(
	ctx context.Context,
	topic string,
) (
	result []string,
	err error,
) {
	return dispatch.resolve(ctx).Calls.List(ctx, topic)
}

func (dispatch ctxCalls) Fail(
	ctx context.Context,
	waitId string,
	reason string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Calls.Fail(ctx, waitId, reason)
}
