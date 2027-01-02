package threadhost

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/operationport"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadwire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

func (t *threads) Get(
	ctx context.Context,
	id string,
) (
	result witabi.Result[wittypes.ThreadInfo, wittypes.Error],
	err error,
) {
	return witresult.ImportResult(t.get(ctx, thread.ID(id))), nil
}

func (t *threads) get(
	ctx context.Context,
	id thread.ID,
) (
	wired wittypes.ThreadInfo,
	err error,
) {
	call, err := operationport.BoundCall(ctx)
	if err != nil {
		return wittypes.ThreadInfo{}, err
	}
	info, err := t.ports.Reader.Get(ctx, id)
	if err != nil {
		return wittypes.ThreadInfo{}, fmt.Errorf(threadsFailure, "get", err)
	}
	readable, err := t.readable(ctx, call, info)
	if err != nil {
		return wittypes.ThreadInfo{}, err
	}
	if !readable {
		return wittypes.ThreadInfo{}, fault.NotFound{What: "thread " + id.String()}
	}
	return threadwire.Thread(info), nil
}

func (t *threads) readable(
	ctx context.Context,
	call model.Context,
	info threadview.ThreadInfo,
) (
	readable bool,
	err error,
) {
	own := call.ThreadID != "" && call.ThreadID == info.ID && call.Origin.Kind() != event.OriginKindPage
	handled := info.MovedBy == t.owner || t.ports.Creations.CreatedThread(ctx, info.ID)
	if own || handled {
		return true, nil
	}
	return t.sits(ctx, info)
}

func (t *threads) List(
	ctx context.Context,
	folder string,
) (
	result witabi.Result[[]wittypes.ThreadInfo, wittypes.Error],
	err error,
) {
	return witresult.ImportResult(t.list(ctx, model.FolderKey(folder))), nil
}

func (t *threads) list(
	ctx context.Context,
	key model.FolderKey,
) (
	listed []wittypes.ThreadInfo,
	err error,
) {
	call, err := operationport.BoundCall(ctx)
	if err != nil {
		return nil, err
	}
	if err = t.requireOwned(ctx, call.SpaceID, key); err != nil {
		return nil, err
	}
	held, err := t.ports.Reader.List(ctx, t.owner, call.SpaceID, key)
	if err != nil {
		return nil, fmt.Errorf(threadsFailure, "list", err)
	}
	return threadwire.Threads(held), nil
}
