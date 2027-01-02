package due

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
)

type watching struct {
	Drive
	waiting func(ctx context.Context) (ids []string, err error)
}

func NewWatch(
	execute func(ctx context.Context, threadID string) (ran bool, err error),
	waiting func(ctx context.Context) (ids []string, err error),
	finished func(ctx context.Context, threadID string) error,
	background presence.Background,
) Watch {
	return &watching{Drive: NewDrive(moveRequested, execute, finished, background), waiting: waiting}
}

func (w *watching) Resume(
	ctx context.Context,
) error {
	ids, err := w.waiting(ctx)
	if err != nil {
		return fmt.Errorf("lifecycle: resume moves: %w", err)
	}
	for _, id := range ids {
		w.Later(ctx, id)
	}
	return nil
}

func moveRequested(
	st ledger.State,
) bool {
	move, ready := st.MoveReady()
	return ready && move.Phase == runner.MoveRequested
}
