package contract

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

func (t *Threads) List(
	ctx context.Context,
	folder string,
) (
	result runtime.Result[[]runtime.ThreadInfo, runtime.Error],
	err error,
) {
	return importResult(t.list(ctx, model.FolderKey(folder))), nil
}

func (t *Threads) list(
	ctx context.Context,
	key model.FolderKey,
) (
	listed []runtime.ThreadInfo,
	err error,
) {
	call, err := bound(ctx)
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
	return wireThreads(held), nil
}
