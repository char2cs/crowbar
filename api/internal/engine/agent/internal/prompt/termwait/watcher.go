package termwait

import (
	"cmp"
	"context"
	"log/slog"
	"maps"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait/internal/frame"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

const defaultInterval = 2 * time.Second

type Watcher struct {
	deps  Deps
	mu    sync.RWMutex
	state map[string]frame.State
	wake  chan struct{}
}

func NewWatcher(
	deps Deps,
) *Watcher {
	return &Watcher{deps: deps, state: map[string]frame.State{}, wake: make(chan struct{}, 1)}
}

func (w *Watcher) Wait(
	threadID string,
) transcript.AliasAgentTerminalWait {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.state[threadID].Published
}

func (w *Watcher) interval() time.Duration {
	return cmp.Or(w.deps.Interval, defaultInterval)
}

func (w *Watcher) snapshot() map[string]frame.State {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return maps.Clone(w.state)
}

func (w *Watcher) replace(
	next map[string]frame.State,
) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.state = next
}

func (w *Watcher) Run(
	ctx context.Context,
) {
	go func() {
		defer recoverWatch(ctx)
		w.loop(ctx)
	}()
}

func recoverWatch(
	ctx context.Context,
) {
	if recovered := recover(); recovered != nil {
		slog.ErrorContext(ctx, "agent: termwait: recovered panic", "panic", recovered)
	}
}

func (w *Watcher) Wake() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *Watcher) loop(
	ctx context.Context,
) {
	ticker := time.NewTicker(w.interval())
	defer ticker.Stop()
	for w.cycle(ctx, ticker) {
	}
}

func (w *Watcher) cycle(
	ctx context.Context,
	ticker *time.Ticker,
) bool {
	if w.sweep(ctx) {
		return awaitTick(ctx, ticker)
	}
	return w.awaitWake(ctx, ticker)
}

func awaitTick(
	ctx context.Context,
	ticker *time.Ticker,
) bool {
	select {
	case <-ctx.Done():
		return false
	case <-ticker.C:
		return true
	}
}

func (w *Watcher) awaitWake(
	ctx context.Context,
	ticker *time.Ticker,
) bool {
	ticker.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-w.wake:
		ticker.Reset(w.interval())
		return true
	}
}
