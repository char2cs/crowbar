package zone

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"golang.org/x/sys/unix"
)

const (
	closeIdent = 1
	noFile     = -1
)

type fileWatch struct {
	queue     int
	directory int
	path      string
	file      int
	use       sync.Mutex
	closed    bool
}

func watchFile(
	path string,
) (
	watched watch,
	err error,
) {
	directory, err := unix.Open(filepath.Dir(path), unix.O_EVTONLY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", filepath.Dir(path), err)
	}
	queue, err := unix.Kqueue()
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create kqueue: %w", err), unix.Close(directory))
	}
	unix.CloseOnExec(queue)
	opened := &fileWatch{queue: queue, directory: directory, path: path, file: noFile}
	changes := []unix.Kevent_t{
		{Ident: closeIdent, Filter: unix.EVFILT_USER, Flags: unix.EV_ADD},
		written(directory),
	}
	if _, err = unix.Kevent(queue, changes, nil, nil); err != nil {
		return nil, errors.Join(fmt.Errorf("watch %s: %w", filepath.Dir(path), err), opened.release())
	}
	if err = opened.follow(); err != nil {
		return nil, errors.Join(err, opened.release())
	}
	return opened, nil
}

func (w *fileWatch) Wait() (err error) {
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
	if events[0].Ident == uint64(w.directory) {
		return w.follow()
	}
	return nil
}

func (w *fileWatch) Close() (err error) {
	trigger := unix.Kevent_t{Ident: closeIdent, Filter: unix.EVFILT_USER, Fflags: unix.NOTE_TRIGGER}
	if _, err = unix.Kevent(w.queue, []unix.Kevent_t{trigger}, nil, nil); err != nil {
		return fmt.Errorf("wake kqueue: %w", err)
	}
	w.use.Lock()
	defer w.use.Unlock()
	w.closed = true
	if err = w.release(); err != nil {
		return fmt.Errorf("close kqueue: %w", err)
	}
	return nil
}

func (w *fileWatch) follow() (err error) {
	if err = w.unfollow(); err != nil {
		return err
	}
	file, err := unix.Open(w.path, unix.O_EVTONLY|unix.O_CLOEXEC, 0)
	nothingToFollow := slices.ContainsFunc(unfollowable(), func(answer error) bool { return errors.Is(err, answer) })
	if nothingToFollow {
		return nil
	}
	if err != nil {
		return fmt.Errorf("open %s: %w", w.path, err)
	}
	w.file = file
	if _, err = unix.Kevent(w.queue, []unix.Kevent_t{written(file)}, nil, nil); err != nil {
		return fmt.Errorf("watch %s: %w", w.path, err)
	}
	return nil
}

func (w *fileWatch) unfollow() (err error) {
	if w.file == noFile {
		return nil
	}
	followed := w.file
	w.file = noFile
	if err = unix.Close(followed); err != nil {
		return fmt.Errorf("close %s: %w", w.path, err)
	}
	return nil
}

func (w *fileWatch) release() (err error) {
	return errors.Join(w.unfollow(), unix.Close(w.directory), unix.Close(w.queue))
}

func written(
	descriptor int,
) (change unix.Kevent_t) {
	return unix.Kevent_t{Ident: uint64(descriptor), Filter: unix.EVFILT_VNODE, Flags: unix.EV_ADD | unix.EV_CLEAR, Fflags: unix.NOTE_WRITE}
}

func unfollowable() (answers []error) {
	return []error{unix.ENOENT, unix.EACCES, unix.EPERM, unix.ELOOP}
}
