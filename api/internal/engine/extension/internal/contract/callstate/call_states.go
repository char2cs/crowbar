package callstate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type States interface {
	Writes(
		ctx context.Context,
	) (
		writes keyed.Writer,
	)

	OpenOperation(
		ctx context.Context,
	) (
		id string,
	)

	RecordOperation(
		ctx context.Context,
		id string,
	)

	InPrepare(
		ctx context.Context,
	) bool

	CreatedThread(
		ctx context.Context,
		id thread.ID,
	) bool

	RecordThread(
		ctx context.Context,
		id thread.ID,
	)

	CreatedFolder(
		ctx context.Context,
		key model.FolderKey,
	) bool

	RecordFolder(
		ctx context.Context,
		key model.FolderKey,
	)

	NextOrdinal(
		ctx context.Context,
	) (
		ordinal int,
	)
}

type callStates struct {
	unkeyed keyed.Writer
}

func NewCallStates() States {
	return &callStates{unkeyed: keyed.New(nil, "")}
}

func (c *callStates) Writes(
	ctx context.Context,
) (
	writes keyed.Writer,
) {
	state, bound := stateOf(ctx)
	if !bound {
		return c.unkeyed
	}
	return state.writes
}

func (c *callStates) OpenOperation(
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

func (c *callStates) RecordOperation(
	ctx context.Context,
	id string,
) {
	if state, bound := stateOf(ctx); bound {
		state.recordOperation(id)
	}
}

func (c *callStates) InPrepare(
	ctx context.Context,
) bool {
	state, bound := stateOf(ctx)
	return bound && state.prepared()
}

func (c *callStates) CreatedThread(
	ctx context.Context,
	id thread.ID,
) bool {
	state, bound := stateOf(ctx)
	return bound && state.createdThread(id)
}

func (c *callStates) RecordThread(
	ctx context.Context,
	id thread.ID,
) {
	if state, bound := stateOf(ctx); bound {
		state.recordThread(id)
	}
}

func (c *callStates) CreatedFolder(
	ctx context.Context,
	key model.FolderKey,
) bool {
	state, bound := stateOf(ctx)
	return bound && state.createdFolder(key)
}

func (c *callStates) RecordFolder(
	ctx context.Context,
	key model.FolderKey,
) {
	if state, bound := stateOf(ctx); bound {
		state.recordFolder(key)
	}
}

func (c *callStates) NextOrdinal(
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
	state State,
) (
	bound context.Context,
) {
	return context.WithValue(ctx, callStateKey{}, state)
}

func stateOf(
	ctx context.Context,
) (
	state *callState,
	bound bool,
) {
	state, bound = ctx.Value(callStateKey{}).(*callState)
	return state, bound
}
