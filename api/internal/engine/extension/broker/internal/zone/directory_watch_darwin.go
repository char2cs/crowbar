package zone

import (
	"errors"
	"fmt"
	"os"
	"sync"

	"golang.org/x/sys/unix"
)

const closeIdent = 1

type directoryWatch struct {
	queue     int
	directory int
	use       sync.Mutex
	closed    bool
}

func watchDirectory(
	path string,
) (
	watched watch,
	err error,
) {
	directory, err := unix.Open(path, unix.O_EVTONLY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	queue, err := unix.Kqueue()
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create kqueue: %w", err), unix.Close(directory))
	}
	unix.CloseOnExec(queue)
	changes := []unix.Kevent_t{
		{Ident: closeIdent, Filter: unix.EVFILT_USER, Flags: unix.EV_ADD},
		{Ident: uint64(directory), Filter: unix.EVFILT_VNODE, Flags: unix.EV_ADD | unix.EV_CLEAR, Fflags: unix.NOTE_WRITE},
	}
	if _, err = unix.Kevent(queue, changes, nil, nil); err != nil {
		return nil, errors.Join(fmt.Errorf("watch %s: %w", path, err), unix.Close(queue), unix.Close(directory))
	}
	return &directoryWatch{queue: queue, directory: directory}, nil
}

func (w *directoryWatch) Wait() (err error) {
	w.use.Lock()
	defer w.use.Unlock()
	if w.closed {
		return os.ErrClosed
	}
	events := []unix.Kevent_t{{}}
	_, err = unix.Kevent(w.queue, nil, events, nil)
	for errors.Is(err, unix.EINTR) {
		_, err = unix.Kevent(w.queue, nil, events, nil)
	}
	if err != nil {
		return fmt.Errorf("wait on kqueue: %w", err)
	}
	if events[0].Filter == unix.EVFILT_USER {
		return os.ErrClosed
	}
	return nil
}

func (w *directoryWatch) Close() (err error) {
	trigger := unix.Kevent_t{Ident: closeIdent, Filter: unix.EVFILT_USER, Fflags: unix.NOTE_TRIGGER}
	if _, err = unix.Kevent(w.queue, []unix.Kevent_t{trigger}, nil, nil); err != nil {
		return fmt.Errorf("wake kqueue: %w", err)
	}
	w.use.Lock()
	defer w.use.Unlock()
	w.closed = true
	if err = errors.Join(unix.Close(w.queue), unix.Close(w.directory)); err != nil {
		return fmt.Errorf("close kqueue: %w", err)
	}
	return nil
}
