package agent

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Threads struct {
	thread  *thread.Thread
	records *thread.RecordStore
	request *lifecycle.MoveRequest
	cancel  *lifecycle.MoveCancel
}

func newThreads(
	stage *stages,
) *Threads {
	return &Threads{
		thread:  stage.thread,
		records: stage.records,
		request: stage.moves.request,
		cancel:  stage.moves.cancel,
	}
}

func (t *Threads) Move(
	ctx context.Context,
	id string,
	move ledger.Move,
) (
	bool,
	error,
) {
	return t.request.Request(ctx, id, move)
}

func (t *Threads) CancelMove(
	ctx context.Context,
	id string,
	reason string,
) error {
	return t.cancel.Cancel(ctx, id, reason)
}

func (t *Threads) Start(
	ctx context.Context,
	id string,
) (
	Thread,
	error,
) {
	return t.thread.Start(ctx, id)
}

func (t *Threads) Create(
	ctx context.Context,
	spec ThreadSpec,
) (
	Thread,
	error,
) {
	return t.thread.Create(ctx, spec)
}

func (t *Threads) Get(
	ctx context.Context,
	id string,
) (
	Thread,
	error,
) {
	return t.thread.Get(ctx, id)
}

func (t *Threads) List(
	ctx context.Context,
	spaceID string,
) (
	[]Thread,
	error,
) {
	return t.records.ListBySpace(ctx, spaceID)
}

func (t *Threads) Rename(
	ctx context.Context,
	id string,
	title string,
	source string,
) error {
	return t.thread.Rename(ctx, id, title, source)
}

func (t *Threads) Delete(
	ctx context.Context,
	id string,
) error {
	return t.thread.Delete(ctx, id)
}

func (t *Threads) ApplyMove(
	ctx context.Context,
	id string,
	requestID string,
	note string,
) error {
	return t.thread.ApplyMove(ctx, id, requestID, note)
}

func (t *Threads) FailMove(
	ctx context.Context,
	id string,
	requestID string,
	reason string,
) error {
	return t.thread.FailMove(ctx, id, requestID, reason)
}

func (t *Threads) Fail(
	ctx context.Context,
	id string,
	reason string,
) (
	Thread,
	error,
) {
	return t.thread.Fail(ctx, id, reason)
}

func (t *Threads) Retry(
	ctx context.Context,
	id string,
) (
	Thread,
	error,
) {
	return t.thread.Retry(ctx, id)
}

func (t *Threads) SetPermissionLevel(
	ctx context.Context,
	id string,
	level string,
) error {
	return t.thread.SetPermissionLevel(ctx, id, level)
}

func (t *Threads) SetSurface(
	ctx context.Context,
	id string,
	surface string,
) error {
	return t.thread.SetSurface(ctx, id, surface)
}

func (t *Threads) SetSelection(
	ctx context.Context,
	id string,
	model string,
	effort string,
) error {
	return t.thread.SetSelection(ctx, id, model, effort)
}
