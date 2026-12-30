//go:build !darwin

package notify

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"syscall"

	"github.com/fsnotify/fsnotify"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

type treeBackend struct {
	fsw    *fsnotify.Watcher
	spec   stream.Spec
	out    chan stream.Event
	drain  chan struct{}
	done   chan struct{}
	exited chan struct{}
	end    func()
	close  func() error

	marking sync.WaitGroup
}

func NewTree(
	ctx context.Context,
	spec stream.Spec,
) (
	be stream.Backend,
	err error,
) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, watchLimit(fmt.Errorf("new fsnotify watcher: %w", err))
	}
	b := &treeBackend{
		fsw:    fsw,
		spec:   spec,
		out:    make(chan stream.Event),
		drain:  make(chan struct{}),
		done:   make(chan struct{}),
		exited: make(chan struct{}),
	}
	b.end = sync.OnceFunc(func() { close(b.drain) })
	b.close = sync.OnceValue(b.shut)
	if err = b.arm(ctx); err != nil {
		return nil, errors.Join(watchLimit(err), fsw.Close())
	}
	go b.relay()
	be = b
	return be, nil
}

func (b *treeBackend) arm(
	ctx context.Context,
) error {
	for _, anchor := range b.spec.Anchors {
		if err := b.add(filepath.Dir(anchor)); err != nil {
			return fmt.Errorf("add what holds %s: %w", anchor, err)
		}
	}
	if b.spec.Tree == "" {
		return nil
	}
	if err := b.addRecursive(ctx, b.spec.Tree); err != nil {
		return fmt.Errorf("add recursive %s: %w", b.spec.Tree, err)
	}
	return nil
}

func (b *treeBackend) Events() <-chan stream.Event {
	return b.out
}

func (b *treeBackend) Errors() <-chan error {
	return nil
}

func (b *treeBackend) Drain() {
	b.end()
}

func (b *treeBackend) Created(
	ctx context.Context,
	path string,
) {
	if !safepath.Under(path, b.spec.Tree) {
		return
	}
	err := b.addRecursive(ctx, path)
	if isReportableFollowError(ctx, err) {
		slog.WarnContext(ctx, "watch: follow new directory", "path", path, "err", err)
	}
}

func isReportableFollowError(
	ctx context.Context,
	err error,
) bool {
	if err == nil || ctx.Err() != nil {
		return false
	}
	return !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, fsnotify.ErrClosed)
}

func (b *treeBackend) Removed(
	path string,
) {
	dropWatch(b.fsw, path)
}

func dropWatch(
	fsw *fsnotify.Watcher,
	path string,
) {
	err := fsw.Remove(path)
	if err != nil && !isGoneWatch(err) {
		slog.Warn("watch: drop watch", "path", path, "err", err)
	}
}

func isGoneWatch(
	err error,
) bool {
	return errors.Is(err, fsnotify.ErrNonExistentWatch) || errors.Is(err, syscall.EINVAL)
}

func (b *treeBackend) Close() error {
	return b.close()
}

func (b *treeBackend) shut() error {
	close(b.done)
	err := b.fsw.Close()
	<-b.exited
	b.marking.Wait()
	return err
}

func (b *treeBackend) relay() {
	defer close(b.exited)
	defer close(b.out)
	drain := (<-chan struct{})(b.drain)
	barriers := make(map[string]struct{})
	for more := true; more; {
		drain, more = b.step(drain, barriers)
	}
}

func (b *treeBackend) step(
	drain <-chan struct{},
	barriers map[string]struct{},
) (
	undrained <-chan struct{},
	more bool,
) {
	select {
	case evt, ok := <-b.fsw.Events:
		_, reached := barriers[evt.Name]
		return drain, ok && !reached && b.send(evt)
	case _, ok := <-b.fsw.Errors:
		if ok && len(barriers) > 0 {
			b.raise(barriers)
		}
		return drain, ok
	case <-drain:
		b.raise(barriers)
		return nil, true
	case <-b.done:
		return drain, false
	}
}

func (b *treeBackend) send(
	evt fsnotify.Event,
) bool {
	select {
	case b.out <- evt:
		return true
	case <-b.done:
		return false
	}
}

func (b *treeBackend) raise(
	barriers map[string]struct{},
) {
	dir, err := os.MkdirTemp("", "crowbar-watch-barrier-*")
	if err != nil {
		slog.Warn("watch: drain barrier, the replaced watch keeps running", "root", b.spec.Tree, "err", err)
		return
	}
	barriers[dir] = struct{}{}
	b.marking.Go(func() { b.mark(dir) })
}

func (b *treeBackend) mark(
	dir string,
) {
	if err := errors.Join(b.fsw.Add(dir), os.Remove(dir)); err != nil {
		slog.Warn("watch: drain barrier, the replaced watch keeps running", "root", b.spec.Tree, "err", err)
	}
}

func (b *treeBackend) addRecursive(
	ctx context.Context,
	root string,
) error {
	return filepath.WalkDir(root, func(
		path string,
		d fs.DirEntry,
		walkErr error,
	) error {
		return b.visit(ctx, path, d, walkErr)
	})
}

func isWalkableDir(
	d fs.DirEntry,
	walkErr error,
) bool {
	return walkErr == nil && d.IsDir()
}

func (b *treeBackend) visit(
	ctx context.Context,
	path string,
	d fs.DirEntry,
	walkErr error,
) error {
	if !isWalkableDir(d, walkErr) {
		return nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if b.spec.Skip(path) {
		return filepath.SkipDir
	}
	addErr := b.fsw.Add(path)
	passedOver := errors.Is(addErr, fs.ErrPermission) || errors.Is(addErr, fs.ErrNotExist)
	if passedOver {
		return filepath.SkipDir
	}
	return addErr
}

func (b *treeBackend) add(
	dir string,
) error {
	err := b.fsw.Add(dir)
	if errors.Is(err, fs.ErrPermission) {
		slog.Warn("watch: directory not watched", "dir", dir, "err", err)
	}
	if isIgnorableAddError(err) {
		return nil
	}
	return err
}

func isIgnorableAddError(
	err error,
) bool {
	ignorable := []error{fs.ErrNotExist, fs.ErrPermission, fsnotify.ErrClosed}
	return slices.ContainsFunc(ignorable, func(target error) bool {
		return errors.Is(err, target)
	})
}
