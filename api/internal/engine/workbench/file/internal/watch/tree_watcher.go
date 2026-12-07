package watch

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"sync"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/domain"
)

type TreeWatcher struct {
	key        string
	root       string
	globs      []string
	skip       Matcher
	dispatcher Dispatcher

	mu       sync.Mutex
	cancel   context.CancelFunc
	started  bool
	stopped  bool
	loopDone chan struct{}
}

func NewViewerTree(
	key string,
	root string,
	skip Matcher,
	dispatcher Dispatcher,
) *TreeWatcher {
	return &TreeWatcher{
		key:        key,
		root:       root,
		skip:       skip,
		dispatcher: dispatcher,
		loopDone:   make(chan struct{}),
	}
}

func NewOwnerTree(
	key string,
	root string,
	ignoreGlobs []string,
	skip Matcher,
	dispatcher Dispatcher,
) (
	w *TreeWatcher,
	err error,
) {
	for _, glob := range ignoreGlobs {
		if !doublestar.ValidatePattern(glob) {
			return nil, fmt.Errorf("watch: ignore glob %q: %w", glob, doublestar.ErrBadPattern)
		}
	}
	w = NewViewerTree(key, root, skip, dispatcher)
	w.globs = ignoreGlobs
	return w, nil
}

func (w *TreeWatcher) Start(
	ctx context.Context,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	be, err := newBackend(ctx, watchSpec{tree: w.root, skip: w.skipDir})
	if err != nil {
		return fmt.Errorf("watch: start %s: %w", w.root, err)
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

func (w *TreeWatcher) Stop() {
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

func (w *TreeWatcher) loop(
	ctx context.Context,
	be backend,
) {
	defer close(w.loopDone)
	defer safego.Recover("workbench.file.watch.loop")
	defer func() {
		if err := be.close(); err != nil {
			slog.Warn("watch: close backend", "root", w.root, "err", err)
		}
	}()
	pending := newBurst()
	defer pending.stop()
	events, errs := be.events(), be.errors()
	for more := true; more; {
		errs, more = w.step(ctx, be, pending, events, errs)
	}
}

func (w *TreeWatcher) step(
	ctx context.Context,
	be backend,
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
		pending.add(evt.Name, evt.Op)
		return errs, true
	case _, ok := <-errs:
		if !ok {
			return nil, true
		}
		return errs, true
	case <-pending.ready():
		w.flush(ctx, be, pending.take())
		return errs, true
	case <-ctx.Done():
		return errs, false
	}
}

func (w *TreeWatcher) flush(
	ctx context.Context,
	be backend,
	events []event,
) {
	for _, evt := range events {
		w.handle(ctx, be, evt)
	}
}

func (w *TreeWatcher) handle(
	ctx context.Context,
	be backend,
	evt event,
) {
	if tr, ok := be.(tracker); ok {
		track(ctx, tr, evt)
	}
	if w.ignored(evt.Name) {
		return
	}
	w.dispatcher.OnFileChange(ctx, domain.FileChangeEvent{
		Type:      classifyChange(evt.Op),
		Authority: domain.DocumentAuthorityWorkspace,
		Path:      w.relPath(evt.Name),
		WsID:      w.key,
	})
}

func track(
	ctx context.Context,
	tr tracker,
	evt event,
) {
	if evt.Op&opCreate != 0 {
		tr.created(ctx, evt.Name)
	}
	if evt.Op&opRemove != 0 {
		tr.removed(evt.Name)
	}
}

func (w *TreeWatcher) ignored(
	path string,
) bool {
	return w.globbed(path) || w.skip.MatchFile(path)
}

func (w *TreeWatcher) skipDir(
	path string,
) bool {
	if path == w.root {
		return false
	}
	return w.globbed(path) || w.skip.MatchDir(path)
}

func (w *TreeWatcher) globbed(
	path string,
) bool {
	rel := filepath.ToSlash(w.relPath(path))
	for _, glob := range w.globs {
		if ok, err := doublestar.Match(glob, rel); err == nil && ok {
			return true
		}
	}
	return false
}

func (w *TreeWatcher) relPath(
	absPath string,
) string {
	rel, err := filepath.Rel(w.root, absPath)
	if err != nil {
		return absPath
	}
	return rel
}
