package wacogo

import "context"

type ctxThreads struct{ resolve func(context.Context) Imports }

func (dispatch ctxThreads) Create(
	ctx context.Context,
	spec ThreadSpec,
) (
	result Result[string, Error],
	err error,
) {
	return dispatch.resolve(ctx).Threads.Create(ctx, spec)
}

func (dispatch ctxThreads) List(
	ctx context.Context,
	folder string,
) (
	result Result[[]ThreadInfo, Error],
	err error,
) {
	return dispatch.resolve(ctx).Threads.List(ctx, folder)
}

func (dispatch ctxThreads) Move(
	ctx context.Context,
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Threads.Move(ctx, id, folder, prepare, prepareValues)
}

func (dispatch ctxThreads) Get(
	ctx context.Context,
	id string,
) (
	result Result[ThreadInfo, Error],
	err error,
) {
	return dispatch.resolve(ctx).Threads.Get(ctx, id)
}

func (dispatch ctxThreads) Post(
	ctx context.Context,
	id string,
	text string,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Threads.Post(ctx, id, text)
}

func (dispatch ctxThreads) Delete(
	ctx context.Context,
	id string,
) (
	result Result[Unit, Error],
	err error,
) {
	return dispatch.resolve(ctx).Threads.Delete(ctx, id)
}
