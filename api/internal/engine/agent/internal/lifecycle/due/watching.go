package due

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"
)

type watching struct {
	execute    func(ctx context.Context, threadID string) (ran bool, err error)
	waiting    func(ctx context.Context) (ids []string, err error)
	background presence.Background
}

func NewWatch(
	execute func(ctx context.Context, threadID string) (ran bool, err error),
	waiting func(ctx context.Context) (ids []string, err error),
	background presence.Background,
) Watch {
	return &watching{execute: execute, waiting: waiting, background: background}
}

func (w *watching) Changed(
	threadID string,
	st ledger.State,
) {
	if move, ready := st.MoveReady(); !ready || move.Phase != runner.MoveRequested {
		return
	}
	w.kick(context.Background(), threadID)
}

func (w *watching) Resume(
	ctx context.Context,
) error {
	ids, err := w.waiting(ctx)
	if err != nil {
		return fmt.Errorf("lifecycle: resume moves: %w", err)
	}
	for _, id := range ids {
		w.kick(ctx, id)
	}
	return nil
}

func (w *watching) kick(
	ctx context.Context,
	threadID string,
) {
	w.background.Run(ctx, func(ctx context.Context) {
		if _, err := w.execute(ctx, threadID); err != nil {
			slog.WarnContext(ctx, "lifecycle: move failed", "thread_id", threadID, "err", err)
		}
	})
}
