package due

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/ledger/runner"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/presence"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/wait"
)

type Watch interface {
	Changed(
		threadID string,
		st ledger.State,
	)
	Resume(
		ctx context.Context,
	) error
}

type watch struct {
	executor   Executor
	waiting    wait.DueWaiting
	background *presence.Background
}

func NewWatch(
	executor Executor,
	waiting wait.DueWaiting,
	background *presence.Background,
) Watch {
	return &watch{executor: executor, waiting: waiting, background: background}
}

func (w *watch) Changed(
	threadID string,
	st ledger.State,
) {
	if move, ready := st.MoveReady(); !ready || move.Phase != runner.MoveRequested {
		return
	}
	w.kick(context.Background(), threadID)
}

func (w *watch) Resume(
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

func (w *watch) kick(
	ctx context.Context,
	threadID string,
) {
	w.background.Run(ctx, func(ctx context.Context) {
		if _, err := w.executor.Execute(ctx, threadID); err != nil {
			slog.WarnContext(ctx, "lifecycle: move failed", "thread_id", threadID, "err", err)
		}
	})
}
