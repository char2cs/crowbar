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
	entryNotes  = unix.NOTE_WRITE | unix.NOTE_DELETE | unix.NOTE_RENAME | unix.NOTE_REVOKE
)

type entries struct {
	queue  int
	stop   [2]int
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
	e := &entries{
		queue:  queue,
		held:   make(map[int][]string),
		out:    make(chan stream.Event),
		done:   make(chan struct{}),
		exited: make(chan struct{}),
	}
	if err := unix.Pipe(e.stop[:]); err != nil {
		return nil, errors.Join(entryLimit(fmt.Errorf("watch: stop pipe: %w", err)), unix.Close(queue))
	}
	if err := e.arm(paths); err != nil {
		return nil, errors.Join(entryLimit(err), unix.Close(e.stop[1]), e.release())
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
	if err := e.register(e.stop[0], unix.EVFILT_READ, 0); err != nil {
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
	unwatchable := errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission)
	if unwatchable {
		return nil
	}
	if err != nil {
		return fmt.Errorf("watch: open %s: %w", folder, err)
	}
	e.held[fd] = names
	return e.register(fd, unix.EVFILT_VNODE, entryNotes)
}

func (e *entries) register(
	fd int,
	filter int,
	notes uint32,
) error {
	var change unix.Kevent_t
	unix.SetKevent(&change, fd, filter, unix.EV_ADD|unix.EV_CLEAR)
	change.Fflags = notes
	if _, err := unix.Kevent(e.queue, []unix.Kevent_t{change}, nil, nil); err != nil {
		return fmt.Errorf("watch: register with kqueue: %w", err)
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
	err := unix.Close(e.stop[1])
	<-e.exited
	return errors.Join(err, e.release())
}

func (e *entries) release() error {
	failures := []error{unix.Close(e.stop[0]), unix.Close(e.queue)}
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
		stopping := int(event.Ident) == e.stop[0]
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
