package callstate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type CallStates struct {
	unkeyed *keyed.Writes
}

func NewCallStates() *CallStates {
	return &CallStates{unkeyed: &keyed.Writes{}}
}

func (c *CallStates) Writes(
	ctx context.Context,
) (
	writes *keyed.Writes,
) {
	state, bound := stateOf(ctx)
	if !bound {
		return c.unkeyed
	}
	return state.writes
}

func (c *CallStates) OpenOperation(
	ctx context.Context,
) (
	id string,
) {
	state, bound := stateOf(ctx)
	if !bound {
		return ""
	}
	return state.openOperation()
}

func (c *CallStates) RecordOperation(
	ctx context.Context,
	id string,
) {
	if state, bound := stateOf(ctx); bound {
		state.recordOperation(id)
	}
}

func (c *CallStates) InPrepare(
	ctx context.Context,
) bool {
	state, bound := stateOf(ctx)
	return bound && state.prepare
}

func (c *CallStates) CreatedThread(
	ctx context.Context,
	id thread.ID,
) bool {
	state, bound := stateOf(ctx)
	return bound && state.createdThread(id)
}

func (c *CallStates) RecordThread(
	ctx context.Context,
	id thread.ID,
) {
	if state, bound := stateOf(ctx); bound {
		state.recordThread(id)
	}
}

func (c *CallStates) CreatedFolder(
	ctx context.Context,
	key model.FolderKey,
) bool {
	state, bound := stateOf(ctx)
	return bound && state.createdFolder(key)
}

func (c *CallStates) RecordFolder(
	ctx context.Context,
	key model.FolderKey,
) {
	if state, bound := stateOf(ctx); bound {
		state.recordFolder(key)
	}
}

func (c *CallStates) NextOrdinal(
	ctx context.Context,
) (
	ordinal int,
) {
	state, bound := stateOf(ctx)
	if !bound {
		return 0
	}
	return state.nextOrdinal()
}

func WithState(
	ctx context.Context,
	state *CallState,
) (
	bound context.Context,
) {
	return context.WithValue(ctx, callStateKey{}, state)
}

func stateOf(
	ctx context.Context,
) (
	state *CallState,
	bound bool,
) {
	state, bound = ctx.Value(callStateKey{}).(*CallState)
	return state, bound
}
