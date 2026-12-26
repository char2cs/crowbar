package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/creator"
)

func (t *Thread) Create(
	ctx context.Context,
	spec creator.Spec,
) (
	record.Record,
	error,
) {
	return t.creating.Create(ctx, spec)
}

func (t *Thread) Mint(
	ctx context.Context,
	spec creator.Spec,
) (
	record.Record,
	error,
) {
	return t.creating.Mint(ctx, spec)
}

func (t *Thread) Start(
	ctx context.Context,
	id string,
) (
	record.Record,
	error,
) {
	return t.starting.Start(ctx, id)
}

func (t *Thread) Fail(
	ctx context.Context,
	id string,
	reason string,
) (
	record.Record,
	error,
) {
	return t.failing.Fail(ctx, id, reason)
}

func (t *Thread) Retry(
	ctx context.Context,
	id string,
) (
	record.Record,
	error,
) {
	return t.retrying.Retry(ctx, id)
}

func (t *Thread) Recover(
	ctx context.Context,
) error {
	return t.recovering.Recover(ctx)
}
