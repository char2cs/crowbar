package wacogo

import "context"

type ctxCalls struct{ resolve func(context.Context) Imports }

func (dispatch ctxCalls) Pending(
	ctx context.Context,
	timeoutMs uint64,
	onTimeout ToolResult,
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
	value ToolResult,
) (
	result Result[Unit, Error],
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
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Calls.Fail(ctx, waitId, reason)
}
