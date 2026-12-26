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
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

type fileBackend struct {
	fsw     *fsnotify.Watcher
	path    string
	parent  string
	watched string
	out     chan stream.Event
	done    chan struct{}
	exited  chan struct{}
	once    sync.Once
}

func NewFile(
	path string,
) (
	be stream.Backend,
	err error,
) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, watchLimit(fmt.Errorf("new fsnotify watcher: %w", err))
	}
	b := &fileBackend{
		fsw:    fsw,
		path:   path,
		parent: filepath.Dir(path),
		out:    make(chan stream.Event),
		done:   make(chan struct{}),
		exited: make(chan struct{}),
	}
	if err = b.arm(); err != nil {
		return nil, errors.Join(watchLimit(err), fsw.Close())
	}
	go b.relay()
	be = b
	return be, nil
}

func (b *fileBackend) Events() <-chan stream.Event {
	return b.out
}

func (b *fileBackend) Errors() <-chan error {
	return b.fsw.Errors
}

func (b *fileBackend) Created(
	context.Context,
	string,
) {
}

func (b *fileBackend) Removed(string) {}

func (b *fileBackend) Close() (err error) {
	b.once.Do(func() {
		close(b.done)
		err = b.fsw.Close()
		<-b.exited
	})
	return err
}

func (b *fileBackend) relay() {
	defer close(b.exited)
	defer close(b.out)
	for b.step() {
	}
}

func (b *fileBackend) step() bool {
	select {
	case evt, ok := <-b.fsw.Events:
		return ok && b.forward(evt)
	case <-b.done:
		return false
	}
}

func (b *fileBackend) forward(
	evt fsnotify.Event,
) bool {
	switch {
	case evt.Name == b.path:
		return b.send(evt.Op)
	case b.isWatchedDirGone(evt):
		return b.followDirGone()
	case b.isAncestorCreated(evt):
		return b.rearm()
	}
	return true
}

func (b *fileBackend) isWatchedDirGone(
	evt fsnotify.Event,
) bool {
	return evt.Name == b.watched && evt.Op&(fsnotify.Remove|fsnotify.Rename) != 0
}

func (b *fileBackend) isAncestorCreated(
	evt fsnotify.Event,
) bool {
	if b.watched == b.parent {
		return false
	}
	if evt.Op&fsnotify.Create == 0 {
		return false
	}
	return safepath.Under(b.parent, evt.Name)
}

func (b *fileBackend) followDirGone() bool {
	if b.watched == b.parent && !b.send(stream.OpRemove) {
		return false
	}
	return b.rearm()
}

func (b *fileBackend) rearm() bool {
	err := b.arm()
	if err != nil {
		logRearmFailure(b.path, err)
		return true
	}
	return b.reportRecreated()
}

func logRearmFailure(
	path string,
	err error,
) {
	if errors.Is(err, fsnotify.ErrClosed) {
		return
	}
	slog.Warn("watch: re-arm file watch", "path", path, "err", err)
}

func (b *fileBackend) reportRecreated() bool {
	if b.watched != b.parent {
		return true
	}
	if _, err := os.Lstat(b.path); err != nil {
		return true
	}
	return b.send(stream.OpCreate)
}

func (b *fileBackend) send(
	o stream.Op,
) bool {
	select {
	case b.out <- stream.Event{Name: b.path, Op: o}:
		return true
	case <-b.done:
		return false
	}
}

func (b *fileBackend) arm() error {
	for {
		dir, err := b.addNearest()
		if err != nil {
			return err
		}
		if dir == b.watched {
			return nil
		}
		if b.watched != "" {
			dropWatch(b.fsw, b.watched)
		}
		b.watched = dir
		if dir == b.parent {
			return nil
		}
	}
}

func (b *fileBackend) addNearest() (
	dir string,
	err error,
) {
	dir = b.parent
	for {
		err = b.fsw.Add(dir)
		if err == nil {
			return dir, nil
		}
		up := filepath.Dir(dir)
		if !errors.Is(err, fs.ErrNotExist) || up == dir {
			return "", fmt.Errorf("watch %s: %w", dir, err)
		}
		dir = up
	}
}

func watchLimit(
	err error,
) error {
	exhausted := []error{syscall.EMFILE, syscall.ENFILE, syscall.ENOSPC}
	isLimit := slices.ContainsFunc(exhausted, func(target error) bool {
		return errors.Is(err, target)
	})
	if isLimit {
		return fmt.Errorf("%w: %w", owner.ErrWatchLimit, err)
	}
	return err
}
