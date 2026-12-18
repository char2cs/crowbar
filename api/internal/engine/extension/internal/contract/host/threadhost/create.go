package threadhost

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/wire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const createImport = "threads.create"

func (t *threads) Create(
	ctx context.Context,
	wired runtime.ThreadSpec,
) (
	result runtime.Result[string, runtime.Error],
	err error,
) {
	return wire.ImportResult(t.create(ctx, wire.ModelThreadSpec(wired))), nil
}

func (t *threads) create(
	ctx context.Context,
	spec threadview.ThreadSpec,
) (
	id string,
	err error,
) {
	call, err := t.authorize(ctx, startsFromUserOrAgent, startRefusal)
	if err != nil {
		return "", err
	}
	if err = t.requireOwned(ctx, spec.SpaceID, spec.Folder); err != nil {
		return "", err
	}
	depth, err := t.hops(ctx, call)
	if err != nil {
		return "", err
	}
	args, err := json.Marshal(spec)
	if err != nil {
		return "", fault.Failed{Reason: err.Error()}
	}
	created, err := t.ports.Call.Writes(ctx).Create(ctx, createImport, args, func(
		ctx context.Context,
	) (
		[]byte,
		error,
	) {
		made, makeErr := t.make(ctx, spec, depth)
		return []byte(made), makeErr
	})
	if err != nil {
		return "", fmt.Errorf(threadsFailure, "create", err)
	}
	return string(created), nil
}

func (t *threads) make(
	ctx context.Context,
	spec threadview.ThreadSpec,
	depth int,
) (
	made domain.ThreadID,
	err error,
) {
	made, err = t.ports.Creator.Create(ctx, t.owner, spec)
	if err != nil {
		return "", err
	}
	t.ports.Creations.RecordThread(ctx, made)
	if depth > 0 {
		t.ports.Chain.Carry(ctx, made, depth)
	}
	return made, nil
}

func (t *threads) hops(
	ctx context.Context,
	call model.Context,
) (
	depth int,
	err error,
) {
	if call.Origin.Kind() != domain.OriginKindAgent {
		return 0, nil
	}
	depth = t.ports.Chain.Depth(ctx, call.ThreadID) + 1
	if depth > ceiling.InteropChainDepth {
		return 0, verdict.Denied{Denial: verdict.Refused{Reason: scope.LoopReason}}
	}
	return depth, nil
}

const notMovable = "only the call's own thread or one this extension created"

func (t *threads) Move(
	ctx context.Context,
	id string,
	folder string,
	prepare *string,
	prepareValues *string,
) (
	result runtime.Result[runtime.Unit, runtime.Error],
	err error,
) {
	moved := t.move(ctx, domain.ThreadID(id), model.FolderKey(folder), wire.Text(prepare), wire.Text(prepareValues))
	return wire.ImportResult(runtime.Unit{}, moved), nil
}

func (t *threads) move(
	ctx context.Context,
	id domain.ThreadID,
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
		return verdict.Denied{Denial: verdict.Refused{Reason: notMovable}}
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
	id domain.ThreadID,
) bool {
	own := call.ThreadID != "" && call.ThreadID == id
	if own || t.ports.Creations.CreatedThread(ctx, id) {
		return true
	}
	return inMigrate(call) && t.ports.Handoffs.Names(ctx, t.owner, id)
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
