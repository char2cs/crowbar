package callstate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type States struct {
	unkeyed *keyed.Writes
}

func NewStates() *States {
	return &States{unkeyed: &keyed.Writes{}}
}

func (c *States) Writes(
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

func (c *States) OpenOperation(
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

func (c *States) RecordOperation(
	ctx context.Context,
	id string,
) {
	if state, bound := stateOf(ctx); bound {
		state.recordOperation(id)
	}
}

func (c *States) InPrepare(
	ctx context.Context,
) bool {
	state, bound := stateOf(ctx)
	return bound && state.prepare
}

func (c *States) CreatedThread(
	ctx context.Context,
	id domain.ThreadID,
) bool {
	state, bound := stateOf(ctx)
	return bound && state.createdThread(id)
}

func (c *States) RecordThread(
	ctx context.Context,
	id domain.ThreadID,
) {
	if state, bound := stateOf(ctx); bound {
		state.recordThread(id)
	}
}

func (c *States) CreatedFolder(
	ctx context.Context,
	key model.FolderKey,
) bool {
	state, bound := stateOf(ctx)
	return bound && state.createdFolder(key)
}

func (c *States) RecordFolder(
	ctx context.Context,
	key model.FolderKey,
) {
	if state, bound := stateOf(ctx); bound {
		state.recordFolder(key)
	}
}

func (c *States) NextOrdinal(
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
	state *State,
) (
	bound context.Context,
) {
	return context.WithValue(ctx, callStateKey{}, state)
}

func stateOf(
	ctx context.Context,
) (
	state *State,
	bound bool,
) {
	state, bound = ctx.Value(callStateKey{}).(*State)
	return state, bound
}
