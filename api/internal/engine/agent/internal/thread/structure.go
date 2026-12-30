package thread

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record/creation"
)

func (t *Thread) Rename(
	ctx context.Context,
	id string,
	title string,
	source string,
) error {
	return t.renaming.Rename(ctx, id, title, source)
}

func (t *Thread) Delete(
	ctx context.Context,
	id string,
) (
	[]string,
	error,
) {
	return t.removing.Delete(ctx, id)
}

func (t *Thread) DeleteUnless(
	ctx context.Context,
	id string,
	keep func(context.Context, string) (bool, error),
) (
	bool,
	error,
) {
	return t.removing.DeleteUnless(ctx, id, keep)
}

func (t *Thread) ApplyMove(
	ctx context.Context,
	id string,
	requestID string,
	note string,
) error {
	return t.moving.ApplyMove(ctx, id, requestID, note)
}

func (t *Thread) FailMove(
	ctx context.Context,
	id string,
	requestID string,
	reason string,
) error {
	return t.moving.FailMove(ctx, id, requestID, reason)
}

func (t *Thread) Import(
	ctx context.Context,
	spec creation.ImportSpec,
) (
	record.Record,
	error,
) {
	return t.importing.Import(ctx, spec)
}
