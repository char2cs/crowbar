package watch

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/domain"
)

var ErrWatchLimit = errors.New("watch: the OS has no file watches left")

var ErrAlreadyStarted = errors.New("watch: already started")

type FileWatcher struct {
	path string
	emit func(change domain.FileChangeType)

	mu       sync.Mutex
	cancel   context.CancelFunc
	started  bool
	stopped  bool
	loopDone chan struct{}
}

func NewFileWatcher(
	path string,
	emit func(change domain.FileChangeType),
) *FileWatcher {
	return &FileWatcher{path: path, emit: emit, loopDone: make(chan struct{})}
}

func (w *FileWatcher) Start(
	ctx context.Context,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	be, err := newBackend(ctx, watchSpec{tree: w.path, file: true})
	if err != nil {
		return fmt.Errorf("watch: follow %s: %w", w.path, err)
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.started {
		return failStart(ErrAlreadyStarted, be)
	}
	if w.stopped {
		return failStart(context.Canceled, be)
	}
	w.started = true
	loopCtx, cancel := context.WithCancel(ctx)
	w.cancel = cancel
	go w.loop(loopCtx, be)
	return nil
}

func (w *FileWatcher) Stop() {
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

func (w *FileWatcher) loop(
	ctx context.Context,
	be backend,
) {
	defer close(w.loopDone)
	defer safego.Recover("fs.watch.file")
	defer func() {
		if err := be.close(); err != nil {
			slog.Warn("watch: close file backend", "path", w.path, "err", err)
		}
	}()
	pending := newBurst()
	defer pending.stop()
	events, errs := be.events(), be.errors()
	for more := true; more; {
		errs, more = w.step(ctx, pending, events, errs)
	}
}

func (w *FileWatcher) step(
	ctx context.Context,
	pending *burst,
	events <-chan event,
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
		pending.add(w.path, evt.Op)
		return errs, true
	case _, ok := <-errs:
		if !ok {
			return nil, true
		}
		return errs, true
	case <-pending.ready():
		w.flush(pending)
		return errs, true
	case <-ctx.Done():
		return errs, false
	}
}

func (w *FileWatcher) flush(
	pending *burst,
) {
	for _, evt := range pending.take() {
		w.emit(classifyChange(evt.Op))
	}
}

func failStart(
	reason error,
	be backend,
) error {
	if err := be.close(); err != nil {
		return errors.Join(reason, err)
	}
	return reason
}

func classifyChange(
	o op,
) domain.FileChangeType {
	if o&opCreate != 0 {
		return domain.FileChangeCreated
	}
	if o&opRemove != 0 {
		return domain.FileChangeDeleted
	}
	if o&opRename != 0 {
		return domain.FileChangeRenamed
	}
	return domain.FileChangeModified
}
