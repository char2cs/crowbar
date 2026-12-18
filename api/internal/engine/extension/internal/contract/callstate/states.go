package callstate

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/keyed"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type States interface {
	Writes(
		ctx context.Context,
	) (
		writes keyed.Writes,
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
		id domain.ThreadID,
	) bool
	RecordThread(
		ctx context.Context,
		id domain.ThreadID,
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
type states struct {
	unkeyed keyed.Writes
}

func NewStates() *states {
	return &states{unkeyed: keyed.NewWrites(nil, "")}
}

func (c *states) Writes(
	ctx context.Context,
) (
	writes keyed.Writes,
) {
	state, bound := stateOf(ctx)
	if !bound {
		return c.unkeyed
	}
	return state.writes
}

func (c *states) OpenOperation(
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

func (c *states) RecordOperation(
	ctx context.Context,
	id string,
) {
	if state, bound := stateOf(ctx); bound {
		state.recordOperation(id)
	}
}

func (c *states) InPrepare(
	ctx context.Context,
) bool {
	state, bound := stateOf(ctx)
	return bound && state.prepare
}

func (c *states) CreatedThread(
	ctx context.Context,
	id domain.ThreadID,
) bool {
	state, bound := stateOf(ctx)
	return bound && state.createdThread(id)
}

func (c *states) RecordThread(
	ctx context.Context,
	id domain.ThreadID,
) {
	if state, bound := stateOf(ctx); bound {
		state.recordThread(id)
	}
}

func (c *states) CreatedFolder(
	ctx context.Context,
	key model.FolderKey,
) bool {
	state, bound := stateOf(ctx)
	return bound && state.createdFolder(key)
}

func (c *states) RecordFolder(
	ctx context.Context,
	key model.FolderKey,
) {
	if state, bound := stateOf(ctx); bound {
		state.recordFolder(key)
	}
}

func (c *states) NextOrdinal(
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
	current *state,
	bound bool,
) {
	current, bound = ctx.Value(callStateKey{}).(*state)
	return current, bound
}
