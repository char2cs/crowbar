package subtree

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/backend"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

type Lookout struct {
	anchor Anchor

	mu      sync.Mutex
	held    stream.Backend
	stopped bool
	done    chan struct{}
}

func NewLookout(
	anchor Anchor,
) *Lookout {
	return &Lookout{anchor: anchor, done: make(chan struct{})}
}

func (l *Lookout) Start(
	ctx context.Context,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	be, err := backend.New(ctx, stream.Spec{Anchors: l.anchor.Entries})
	if err != nil {
		return fmt.Errorf("watch: look out: %w", err)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.held != nil {
		return backend.Abort(owner.ErrAlreadyStarted, be)
	}
	if l.stopped {
		return backend.Abort(context.Canceled, be)
	}
	l.held = be
	go l.relay(be)
	return nil
}

func (l *Lookout) Retire() {
	l.Stop()
}

func (l *Lookout) Stop() {
	l.mu.Lock()
	l.stopped = true
	held := l.held
	l.mu.Unlock()
	if held == nil {
		return
	}
	if err := held.Close(); err != nil {
		slog.Warn("watch: close lookout", "err", err)
	}
	<-l.done
}

func (l *Lookout) relay(
	be stream.Backend,
) {
	defer close(l.done)
	defer safego.Recover("workbench.file.watch.lookout")
	for evt := range be.Events() {
		l.notice(evt)
	}
}

func (l *Lookout) notice(
	evt stream.Event,
) {
	if l.anchor.Holds(evt.Name) {
		l.anchor.Tell(evt.Op)
	}
}
