//go:build darwin && cgo

package backend

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"sync"

	"golang.org/x/sys/unix"

	"github.com/char2cs/crowbar/api/internal/core/safego"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

const (
	entryEvents = 16
	stopIdent   = 1
	entryNotes  = unix.NOTE_WRITE | unix.NOTE_ATTRIB | unix.NOTE_DELETE | unix.NOTE_RENAME | unix.NOTE_REVOKE
)

type entries struct {
	queue  int
	held   map[int][]string
	out    chan stream.Event
	done   chan struct{}
	exited chan struct{}
	close  func() error
}

func newEntries(
	paths []string,
) (
	be stream.Backend,
	err error,
) {
	queue, err := unix.Kqueue()
	if err != nil {
		return nil, entryLimit(fmt.Errorf("watch: new kqueue: %w", err))
	}
	unix.CloseOnExec(queue)
	e := &entries{
		queue:  queue,
		held:   make(map[int][]string),
		out:    make(chan stream.Event),
		done:   make(chan struct{}),
		exited: make(chan struct{}),
	}
	if err := e.arm(paths); err != nil {
		return nil, errors.Join(entryLimit(err), e.release())
	}
	e.close = sync.OnceValue(e.shut)
	go e.relay()
	return e, nil
}

func entryLimit(
	err error,
) error {
	exhausted := errors.Is(err, unix.EMFILE) || errors.Is(err, unix.ENFILE)
	if exhausted {
		return fmt.Errorf("%w: %w", owner.ErrWatchLimit, err)
	}
	return err
}

func (e *entries) arm(
	paths []string,
) error {
	if err := e.change(unix.Kevent_t{Ident: stopIdent, Filter: unix.EVFILT_USER, Flags: unix.EV_ADD}); err != nil {
		return err
	}
	folders := make(map[string][]string)
	for _, path := range paths {
		folders[filepath.Dir(path)] = append(folders[filepath.Dir(path)], path)
	}
	for folder, names := range folders {
		if err := e.watch(folder, names); err != nil {
			return err
		}
	}
	return nil
}

func (e *entries) watch(
	folder string,
	names []string,
) error {
	fd, err := unix.Open(folder, unix.O_EVTONLY|unix.O_CLOEXEC, 0)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if errors.Is(err, fs.ErrPermission) {
		slog.Warn("watch: directory not watched", "dir", folder, "err", err)
		return nil
	}
	if err != nil {
		return fmt.Errorf("watch: open %s: %w", folder, err)
	}
	e.held[fd] = names
	return e.watchNotes(fd)
}

func (e *entries) watchNotes(
	fd int,
) error {
	var vnode unix.Kevent_t
	unix.SetKevent(&vnode, fd, unix.EVFILT_VNODE, unix.EV_ADD|unix.EV_CLEAR)
	vnode.Fflags = entryNotes
	return e.change(vnode)
}

func (e *entries) change(
	wanted unix.Kevent_t,
) error {
	if _, err := unix.Kevent(e.queue, []unix.Kevent_t{wanted}, nil, nil); err != nil {
		return fmt.Errorf("watch: change kqueue: %w", err)
	}
	return nil
}

func (e *entries) Events() <-chan stream.Event {
	return e.out
}

func (e *entries) Errors() <-chan error {
	return nil
}

func (e *entries) Close() error {
	return e.close()
}

func (e *entries) shut() error {
	close(e.done)
	trigger := unix.Kevent_t{Ident: stopIdent, Filter: unix.EVFILT_USER, Fflags: unix.NOTE_TRIGGER}
	if err := e.change(trigger); err != nil {
		return err
	}
	<-e.exited
	return e.release()
}

func (e *entries) release() error {
	failures := []error{unix.Close(e.queue)}
	for fd := range e.held {
		failures = append(failures, unix.Close(fd))
	}
	return errors.Join(failures...)
}

func (e *entries) relay() {
	defer close(e.exited)
	defer close(e.out)
	defer safego.Recover("workbench.file.watch.entries")
	events := make([]unix.Kevent_t, entryEvents)
	for e.step(events) {
		continue
	}
}

func (e *entries) step(
	events []unix.Kevent_t,
) bool {
	n, err := unix.Kevent(e.queue, nil, events, nil)
	if errors.Is(err, unix.EINTR) {
		return true
	}
	if err != nil {
		slog.Warn("watch: read kqueue", "err", err)
		return false
	}
	return e.forward(events[:n])
}

func (e *entries) forward(
	events []unix.Kevent_t,
) bool {
	for _, event := range events {
		stopping := event.Filter == unix.EVFILT_USER
		if stopping || !e.look(int(event.Ident)) {
			return false
		}
	}
	return true
}

func (e *entries) look(
	fd int,
) bool {
	for _, name := range e.held[fd] {
		if !e.send(name) {
			return false
		}
	}
	return true
}

func (e *entries) send(
	name string,
) bool {
	select {
	case e.out <- stream.Event{Name: name}:
		return true
	case <-e.done:
		return false
	}
}
