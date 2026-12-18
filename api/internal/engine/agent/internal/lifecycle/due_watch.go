package lifecycle

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread"
)

type DueWatch struct {
	executor   DueExecutor
	waiting    DueWaiting
	background *thread.LiveBackground
}

func NewDueWatch(
	executor DueExecutor,
	waiting DueWaiting,
	background *thread.LiveBackground,
) *DueWatch {
	return &DueWatch{executor: executor, waiting: waiting, background: background}
}

func (w *DueWatch) Changed(
	threadID string,
	st ledger.State,
) {
	if move, ready := st.MoveReady(); !ready || move.Phase != ledger.MoveRequested {
		return
	}
	w.kick(context.Background(), threadID)
}

func (w *DueWatch) Resume(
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

func (w *DueWatch) kick(
	ctx context.Context,
	threadID string,
) {
	w.background.Run(ctx, func(ctx context.Context) {
		if _, err := w.executor.Execute(ctx, threadID); err != nil {
			slog.WarnContext(ctx, "lifecycle: move failed", "thread_id", threadID, "err", err)
		}
	})
}
