package threadhost

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/threadwire"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/witresult"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

const createImport = "threads.create"

func (t *threads) Create(
	ctx context.Context,
	wired wittypes.ThreadSpec,
) (
	result witabi.Result[string, wittypes.Error],
	err error,
) {
	return witresult.ImportResult(t.create(ctx, threadwire.ModelThreadSpec(wired))), nil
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
	made thread.ID,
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
	if call.Origin.Kind() != event.OriginKindAgent {
		return 0, nil
	}
	depth = t.ports.Chain.Depth(ctx, call.ThreadID) + 1
	if depth > ceiling.InteropChainDepth {
		return 0, verdict.Denied{Denial: verdict.Refuse(bound.LoopReason)}
	}
	return depth, nil
}
