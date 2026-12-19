package contract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func (t *Threads) Get(
	ctx context.Context,
	id string,
) (
	result runtime.Result[runtime.ThreadInfo, runtime.Error],
	err error,
) {
	return importResult(t.get(ctx, thread.ID(id))), nil
}

func (t *Threads) get(
	ctx context.Context,
	id thread.ID,
) (
	wired runtime.ThreadInfo,
	err error,
) {
	call, err := bound(ctx)
	if err != nil {
		return runtime.ThreadInfo{}, err
	}
	info, err := t.ports.Reader.Get(ctx, id)
	if err != nil {
		return runtime.ThreadInfo{}, fmt.Errorf(threadsFailure, "get", err)
	}
	readable, err := t.readable(ctx, call, info)
	if err != nil {
		return runtime.ThreadInfo{}, err
	}
	if !readable {
		return runtime.ThreadInfo{}, model.NotFound{What: "thread " + id.String()}
	}
	return wireThread(info), nil
}

func (t *Threads) readable(
	ctx context.Context,
	call model.Context,
	info model.ThreadInfo,
) (
	readable bool,
	err error,
) {
	own := call.ThreadID != "" && call.ThreadID == info.ID && call.Origin.Kind() != origin.KindPage
	if own || t.ports.Creations.CreatedThread(ctx, info.ID) {
		return true, nil
	}
	return t.sits(ctx, info)
}
