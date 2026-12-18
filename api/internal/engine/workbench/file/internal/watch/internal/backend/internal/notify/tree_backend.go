//go:build !darwin

package notify

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"slices"
	"syscall"

	"github.com/fsnotify/fsnotify"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/scope"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

type fsnotifyBackend struct {
	fsw  *fsnotify.Watcher
	spec stream.Spec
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
		return nil, fmt.Errorf("new fsnotify watcher: %w", err)
	}
	b := &fsnotifyBackend{fsw: fsw, spec: spec}
	if err = b.arm(ctx); err != nil {
		return nil, errors.Join(err, fsw.Close())
	}
	be = b
	return be, nil
}

func (b *fsnotifyBackend) arm(
	ctx context.Context,
) error {
	if err := b.addRecursive(ctx, b.spec.Tree); err != nil {
		return fmt.Errorf("add recursive %s: %w", b.spec.Tree, err)
	}
	for _, anchor := range b.spec.Anchors {
		b.watchBestEffort(filepath.Dir(anchor))
	}
	return nil
}

func (b *fsnotifyBackend) Events() <-chan stream.Event {
	return b.fsw.Events
}

func (b *fsnotifyBackend) Errors() <-chan error {
	return b.fsw.Errors
}

func (b *fsnotifyBackend) Created(
	ctx context.Context,
	path string,
) {
	if !scope.Under(path, b.spec.Tree) {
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

func (b *fsnotifyBackend) Removed(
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

func (b *fsnotifyBackend) Close() error {
	return b.fsw.Close()
}

func (b *fsnotifyBackend) addRecursive(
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

func (b *fsnotifyBackend) visit(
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
	if errors.Is(addErr, fs.ErrPermission) {
		return filepath.SkipDir
	}
	return addErr
}

func (b *fsnotifyBackend) watchBestEffort(
	dir string,
) {
	if err := b.add(dir); err != nil {
		slog.Warn("watch: directory not watched", "dir", dir, "err", err)
	}
}

func (b *fsnotifyBackend) add(
	dir string,
) error {
	err := b.fsw.Add(dir)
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
