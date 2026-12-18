package lifecycle

import (
	"context"
	"fmt"
	"log/slog"

	threadbackground "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/background"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type DueWatch struct {
	executor   DueExecutor
	waiting    DueWaiting
	background *threadbackground.Background
}

func NewDueWatch(
	executor DueExecutor,
	waiting DueWaiting,
	background *threadbackground.Background,
) *DueWatch {
	return &DueWatch{executor: executor, waiting: waiting, background: background}
}

func (w *DueWatch) Changed(
	threadID string,
	st transcript.AliasLedgerState,
) {
	if move, ready := st.MoveReady(); !ready || move.Phase != transcript.LedgerMoveRequested {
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
