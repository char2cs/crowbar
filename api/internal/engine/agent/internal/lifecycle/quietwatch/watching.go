package quietwatch

import (
	"context"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/quiet"
)

type watching struct {
	judge     quiet.Judge
	locks     Locks
	tasks     Tasks
	mu        sync.Mutex
	seen      map[string]quiet.Verdict
	listeners []func(ctx context.Context, threadID string, verdict quiet.Verdict)
}

func New(
	judge quiet.Judge,
	locks Locks,
	tasks Tasks,
) Watch {
	return &watching{judge: judge, locks: locks, tasks: tasks, seen: map[string]quiet.Verdict{}}
}

func (w *watching) Subscribe(
	listener func(ctx context.Context, threadID string, verdict quiet.Verdict),
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.listeners = append(w.listeners, listener)
}

func (w *watching) Changed(
	threadID string,
) {
	w.tasks.Run(context.Background(), func(ctx context.Context) {
		w.Look(ctx, threadID)
	})
}

func (w *watching) Look(
	ctx context.Context,
	threadID string,
) {
	unlock, err := w.locks.Lock(ctx, threadID)
	if err != nil {
		return
	}
	defer unlock()
	verdict, err := w.judge.Of(ctx, threadID)
	if err != nil {
		slog.WarnContext(ctx, "quiet: watch a thread", "thread_id", threadID, "err", err)
		return
	}
	for _, tell := range w.news(threadID, verdict) {
		tell(ctx, threadID, verdict)
	}
}

func (w *watching) news(
	threadID string,
	verdict quiet.Verdict,
) []func(context.Context, string, quiet.Verdict) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if last, ok := w.seen[threadID]; ok && last.State == verdict.State {
		return nil
	}
	w.seen[threadID] = verdict
	return w.listeners
}
