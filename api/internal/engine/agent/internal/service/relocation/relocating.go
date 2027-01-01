package relocation

import (
	"cmp"
	"context"
	"fmt"

	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/move/command"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/placement"
)

type relocating struct {
	names   placement.Names
	request command.Request
	cancel  interface {
		Cancel(ctx context.Context, threadID string, withdrawal ledgermove.Withdrawal) (string, error)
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
	name, err := r.names.PlaceName(ctx, thread.ID(id), move.To)
	if err != nil {
		return false, fmt.Errorf("agent: move %s: %w", id, err)
	}
	move.Label = cmp.Or(move.Label, name, move.ToKey)
	return r.request.Request(ctx, id, move)
}

func (r relocating) CancelMove(
	ctx context.Context,
	id string,
	withdrawal ledgermove.Withdrawal,
) (
	withdrawn string,
	err error,
) {
	return r.cancel.Cancel(ctx, id, withdrawal)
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
