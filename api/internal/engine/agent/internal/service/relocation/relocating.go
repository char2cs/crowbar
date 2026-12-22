package relocation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move/command"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
)

type relocating struct {
	request command.Request
	cancel  interface {
		Cancel(ctx context.Context, threadID, reason string) error
	}
	thread interface {
		ApplyMove(ctx context.Context, id, requestID, note string) error
		FailMove(ctx context.Context, id, requestID, reason string) error
	}
}

func (r relocating) Move(
	ctx context.Context,
	id string,
	move runner.Move,
) (
	bool,
	error,
) {
	return r.request.Request(ctx, id, move)
}

func (r relocating) CancelMove(
	ctx context.Context,
	id string,
	reason string,
) error {
	return r.cancel.Cancel(ctx, id, reason)
}

func (r relocating) ApplyMove(
	ctx context.Context,
	id string,
	requestID string,
	note string,
) error {
	return r.thread.ApplyMove(ctx, id, requestID, note)
}

func (r relocating) FailMove(
	ctx context.Context,
	id string,
	requestID string,
	reason string,
) error {
	return r.thread.FailMove(ctx, id, requestID, reason)
}
