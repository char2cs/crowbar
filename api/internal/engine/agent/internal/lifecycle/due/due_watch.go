package due

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/wait"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type Watch struct {
	executor   Executor
	waiting    wait.DueWaiting
	background *thread.LiveBackground
}

func NewWatch(
	executor Executor,
	waiting wait.DueWaiting,
	background *thread.LiveBackground,
) *Watch {
	return &Watch{executor: executor, waiting: waiting, background: background}
}

func (w *Watch) Changed(
	threadID string,
	st ledger.State,
) {
	if move, ready := st.MoveReady(); !ready || move.Phase != ledger.MoveRequested {
		return
	}
	w.kick(context.Background(), threadID)
}

func (w *Watch) Resume(
	ctx context.Context,
) error {
	ids, err := w.waiting.Threads(ctx)
	if err != nil {
		return fmt.Errorf("lifecycle: resume moves: %w", err)
	}
	for _, id := range ids {
		w.kick(ctx, id)
	}
	return nil
}

func (w *Watch) kick(
	ctx context.Context,
	threadID string,
) {
	w.background.Run(ctx, func(ctx context.Context) {
		if _, err := w.executor.Execute(ctx, threadID); err != nil {
			slog.WarnContext(ctx, "lifecycle: move failed", "thread_id", threadID, "err", err)
		}
	})
}
