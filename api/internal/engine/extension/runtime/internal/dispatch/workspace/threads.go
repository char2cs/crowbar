package workspace

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type ctxThreads struct {
	resolve func(context.Context) wit.Imports
}

func (dispatch ctxThreads) Create(
	ctx context.Context,
	spec wittypes.ThreadSpec,
) (
	result witabi.Result[string, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Threads.Create(ctx, spec)
}

func (dispatch ctxThreads) List(
	ctx context.Context,
	folder string,
) (
	result witabi.Result[[]wittypes.ThreadInfo, wittypes.Error],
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
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Threads.Move(ctx, id, folder, prepare, prepareValues)
}

func (dispatch ctxThreads) Get(
	ctx context.Context,
	id string,
) (
	result witabi.Result[wittypes.ThreadInfo, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Threads.Get(ctx, id)
}

func (dispatch ctxThreads) Post(
	ctx context.Context,
	id string,
	text string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Threads.Post(ctx, id, text)
}

func (dispatch ctxThreads) Delete(
	ctx context.Context,
	id string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	return dispatch.resolve(ctx).Threads.Delete(ctx, id)
}
