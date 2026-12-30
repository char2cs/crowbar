package subtree

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/backend"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

const (
	moves     = stream.OpCreate | stream.OpRemove | stream.OpRename
	parentDir = ".."
)

type Watcher struct {
	key        string
	root       string
	globs      []string
	skip       Matcher
	report     model.Report
	dispatcher Dispatcher
	anchor     Anchor

	mu       sync.Mutex
	cancel   context.CancelFunc
	started  bool
	stopped  bool
	loopDone chan struct{}
	retiring chan struct{}
	retire   func()
}

func New(
	key string,
	root string,
	ignoreGlobs []string,
	skip Matcher,
	report model.Report,
	dispatcher Dispatcher,
	anchor Anchor,
) (
	w *Watcher,
	err error,
) {
	for _, glob := range ignoreGlobs {
		if !doublestar.ValidatePattern(glob) {
			return nil, fmt.Errorf("watch: ignore glob %q: %w", glob, doublestar.ErrBadPattern)
		}
	}
	retiring := make(chan struct{})
	return &Watcher{
		retiring:   retiring,
		retire:     sync.OnceFunc(func() { close(retiring) }),
		key:        key,
		root:       root,
		globs:      ignoreGlobs,
		skip:       skip,
		report:     report,
		dispatcher: dispatcher,
		anchor:     anchor,
		loopDone:   make(chan struct{}),
	}, nil
}

func (w *Watcher) Start(
	ctx context.Context,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	be, err := backend.New(ctx, stream.Spec{Tree: w.root, Skip: w.skipDir, Anchors: w.anchor.Entries})
	if err != nil {
		return fmt.Errorf("watch: start %s: %w", w.root, err)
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

func (w *Watcher) Retire() {
	w.mu.Lock()
	w.stopped = true
	started := w.started
	w.mu.Unlock()
	if !started {
		return
	}
	w.retire()
	<-w.loopDone
}

func (w *Watcher) Stop() {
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

func (w *Watcher) loop(
	ctx context.Context,
	be stream.Backend,
) {
	defer close(w.loopDone)
	defer safego.Recover("workbench.file.watch.loop")
	defer func() {
		if err := be.Close(); err != nil {
			slog.Warn("watch: close backend", "root", w.root, "err", err)
		}
	}()
	pending := backend.NewBurst()
	defer pending.Stop()
	events, errs := be.Events(), be.Errors()
	var retiring <-chan struct{} = w.retiring
	for more := true; more; {
		errs, retiring, more = w.step(ctx, be, pending, events, errs, retiring)
	}
}

func (w *Watcher) step(
	ctx context.Context,
	be stream.Backend,
	pending *backend.Burst,
	events <-chan stream.Event,
	errs <-chan error,
	retiring <-chan struct{},
) (
	remaining <-chan error,
	unretired <-chan struct{},
	more bool,
) {
	select {
	case evt, ok := <-events:
		if !ok {
			w.flush(ctx, be, pending.Take())
			return errs, retiring, false
		}
		w.take(pending, evt)
		return errs, retiring, true
	case _, ok := <-errs:
		if !ok {
			return nil, retiring, true
		}
		return errs, retiring, true
	case <-pending.Ready():
		w.flush(ctx, be, pending.Take())
		return errs, retiring, true
	case <-retiring:
		return errs, nil, w.drain(ctx, be, pending)
	case <-ctx.Done():
		return errs, retiring, false
	}
}

func (w *Watcher) take(
	pending *backend.Burst,
	evt stream.Event,
) {
	if w.moved(evt) {
		w.anchor.Moved()
		return
	}
	if w.outside(evt.Name) {
		return
	}
	pending.Add(evt.Name, evt.Op)
}

func (w *Watcher) moved(
	evt stream.Event,
) bool {
	return evt.Op&moves != 0 && slices.Contains(w.anchor.Entries, filepath.Clean(evt.Name))
}

func (w *Watcher) outside(
	path string,
) bool {
	rel := w.relPath(path)
	return rel == parentDir || strings.HasPrefix(rel, parentDir+string(filepath.Separator))
}

func (w *Watcher) drain(
	ctx context.Context,
	be stream.Backend,
	pending *backend.Burst,
) (
	draining bool,
) {
	d, ok := be.(drainer)
	if !ok {
		w.flush(ctx, be, pending.Take())
		return false
	}
	d.Drain()
	return true
}

func (w *Watcher) flush(
	ctx context.Context,
	be stream.Backend,
	events []stream.Event,
) {
	for _, evt := range events {
		if ctx.Err() != nil {
			return
		}
		w.handle(ctx, be, evt)
	}
}

func (w *Watcher) handle(
	ctx context.Context,
	be stream.Backend,
	evt stream.Event,
) {
	if tr, ok := be.(tracker); ok {
		track(ctx, tr, evt)
	}
	if w.ignored(evt.Name) {
		return
	}
	w.dispatcher.OnTreeChange(ctx, w.report, filechange.Event{
		Type:      backend.Classify(evt.Op),
		Authority: document.AuthorityWorkspace,
		Path:      w.relPath(evt.Name),
		WsID:      w.key,
	})
}

func track(
	ctx context.Context,
	tr tracker,
	evt stream.Event,
) {
	if evt.Op&stream.OpCreate != 0 {
		tr.Created(ctx, evt.Name)
	}
	if evt.Op&stream.OpRemove != 0 {
		tr.Removed(evt.Name)
	}
}

func (w *Watcher) ignored(
	path string,
) bool {
	return w.globbed(path) || w.skip.MatchFile(path)
}

func (w *Watcher) skipDir(
	path string,
) bool {
	if path == w.root {
		return false
	}
	return w.globbed(path) || w.skip.MatchDir(path)
}

func (w *Watcher) globbed(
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

func (w *Watcher) relPath(
	absPath string,
) string {
	rel, err := filepath.Rel(w.root, absPath)
	if err != nil {
		return absPath
	}
	return rel
}
