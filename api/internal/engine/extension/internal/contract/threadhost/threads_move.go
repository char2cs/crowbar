package threadhost

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const notMovable = "only the call's own thread or one this extension created"

func (t *threads) Move(
	ctx context.Context,
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) (
	result witabi.Result[witabi.Unit, wittypes.Error],
	err error,
) {
	moved := t.move(ctx, thread.ID(id), model.FolderKey(folder), scope.Text(prepare), scope.Text(prepareValues))
	return witresult.ImportResult(witabi.Unit{}, moved), nil
}

func (t *threads) move(
	ctx context.Context,
	id thread.ID,
	key model.FolderKey,
	prepare string,
	prepareValues string,
) error {
	call, err := t.authorize(ctx, movesFrom, startRefusal)
	if err != nil {
		return err
	}
	info, err := t.ports.Reader.Get(ctx, id)
	if err != nil {
		return fmt.Errorf(threadsFailure, "get", err)
	}
	if !t.movable(ctx, call, id) {
		return verdict.Denied{Denial: verdict.Refuse(notMovable)}
	}
	if err = t.requireTarget(ctx, info.SpaceID, key, prepare); err != nil {
		return err
	}
	if err = t.ports.Mover.Move(ctx, t.owner, id, key, prepare, rawJSON(prepareValues)); err != nil {
		return fmt.Errorf(threadsFailure, "move", err)
	}
	return nil
}

func (t *threads) requireTarget(
	ctx context.Context,
	space string,
	key model.FolderKey,
	prepare string,
) error {
	if prepare == "" {
		return t.requireOwned(ctx, space, key)
	}
	if space == "" {
		return fault.Invalid{Reason: needsSpace}
	}
	return nil
}

func (t *threads) movable(
	ctx context.Context,
	call model.Context,
	id thread.ID,
) bool {
	own := call.ThreadID != "" && call.ThreadID == id
	if own || t.ports.Creations.CreatedThread(ctx, id) {
		return true
	}
	return scope.Migrating(call.Origin) && t.ports.Handoffs.Names(ctx, t.owner, id)
}

func rawJSON(
	value string,
) (
	raw json.RawMessage,
) {
	if value == "" {
		return nil
	}
	return json.RawMessage(value)
}
