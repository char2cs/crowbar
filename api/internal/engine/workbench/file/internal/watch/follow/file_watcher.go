package follow

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/backend"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

type fileWatcher struct {
	path string
	emit func(change filechange.Type)

	mu       sync.Mutex
	cancel   context.CancelFunc
	started  bool
	stopped  bool
	loopDone chan struct{}
}

func NewFile(
	path string,
	emit func(change filechange.Type),
) watch.Proc {
	return &fileWatcher{path: path, emit: emit, loopDone: make(chan struct{})}
}

func (w *fileWatcher) Start(
	ctx context.Context,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	be, err := backend.New(ctx, stream.Spec{Tree: w.path, File: true})
	if err != nil {
		return fmt.Errorf("watch: follow %s: %w", w.path, err)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.started {
		return backend.Abort(owner.ErrAlreadyStarted, be)
	}
	if w.stopped {
		return backend.Abort(context.Canceled, be)
	}
	w.started = true
	loopCtx, cancel := context.WithCancel(ctx)
	w.cancel = cancel
	go w.loop(loopCtx, be)
	return nil
}

func (w *fileWatcher) Stop() {
	w.mu.Lock()
	w.stopped = true
	cancel, started := w.cancel, w.started
	w.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if started {
		<-w.loopDone
	}
}

func (w *fileWatcher) loop(
	ctx context.Context,
	be stream.Backend,
) {
	defer close(w.loopDone)
	defer safego.Recover("fs.watch.file")
	defer func() {
		if err := be.Close(); err != nil {
			slog.Warn("watch: close file backend", "path", w.path, "err", err)
		}
	}()
	pending := backend.NewBurst()
	defer pending.Stop()
	events, errs := be.Events(), be.Errors()
	for more := true; more; {
		errs, more = w.step(ctx, pending, events, errs)
	}
}

func (w *fileWatcher) step(
	ctx context.Context,
	pending *backend.Burst,
	events <-chan stream.Event,
	errs <-chan error,
) (
	remaining <-chan error,
	more bool,
) {
	select {
	case evt, ok := <-events:
		if !ok {
			return errs, false
		}
		pending.Add(w.path, evt.Op)
		return errs, true
	case _, ok := <-errs:
		if !ok {
			return nil, true
		}
		return errs, true
	case <-pending.Ready():
		w.flush(pending)
		return errs, true
	case <-ctx.Done():
		return errs, false
	}
}

func (w *fileWatcher) flush(
	pending *backend.Burst,
) {
	for _, evt := range pending.Take() {
		w.emit(backend.Classify(evt.Op))
	}
}
