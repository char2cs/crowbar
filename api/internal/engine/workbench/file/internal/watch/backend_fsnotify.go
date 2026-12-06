//go:build !darwin

package watch

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"syscall"

	"github.com/fsnotify/fsnotify"
)

type (
	event = fsnotify.Event
	op    = fsnotify.Op
)

const (
	opCreate = fsnotify.Create
	opWrite  = fsnotify.Write
	opRemove = fsnotify.Remove
	opRename = fsnotify.Rename
	opChmod  = fsnotify.Chmod
)

type fsnotifyBackend struct {
	fsw  *fsnotify.Watcher
	spec watchSpec
}

func newBackend(
	ctx context.Context,
	spec watchSpec,
) (backend, error) {
	if spec.file {
		return newFileBackend(spec.tree)
	}
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("new fsnotify watcher: %w", err)
	}
	b := &fsnotifyBackend{fsw: fsw, spec: spec}
	if err := b.addRecursive(ctx, spec.tree); err != nil {
		return nil, errors.Join(fmt.Errorf("add recursive %s: %w", spec.tree, err), fsw.Close())
	}
	for _, anchor := range spec.anchors {
		b.watchBestEffort(filepath.Dir(anchor))
	}
	return b, nil
}

func (b *fsnotifyBackend) events() <-chan event {
	return b.fsw.Events
}

func (b *fsnotifyBackend) errors() <-chan error {
	return b.fsw.Errors
}

func (b *fsnotifyBackend) created(
	ctx context.Context,
	path string,
) {
	if !isUnder(path, b.spec.tree) {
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

func (b *fsnotifyBackend) removed(
	path string,
) {
	dropWatch(b.fsw, path)
}

func dropWatch(
	fsw *fsnotify.Watcher,
	path string,
) {
	err := fsw.Remove(path)
	if err != nil && !errors.Is(err, fsnotify.ErrNonExistentWatch) && !errors.Is(err, syscall.EINVAL) {
		slog.Warn("watch: drop watch", "path", path, "err", err)
	}
}

func (b *fsnotifyBackend) close() error {
	return b.fsw.Close()
}

func (b *fsnotifyBackend) addRecursive(
	ctx context.Context,
	root string,
) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		return b.visit(ctx, path, d, walkErr)
	})
}

func (b *fsnotifyBackend) visit(
	ctx context.Context,
	path string,
	d fs.DirEntry,
	walkErr error,
) error {
	if walkErr != nil || !d.IsDir() {
		return nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return ctxErr
	}
	if b.spec.skip(path) {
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
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) || errors.Is(err, fsnotify.ErrClosed) {
		return nil
	}
	return err
}
