package zone

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

const (
	entryChanges = unix.IN_CREATE | unix.IN_DELETE | unix.IN_MOVED_FROM | unix.IN_MOVED_TO | unix.IN_CLOSE_WRITE
	eventRoom    = unix.SizeofInotifyEvent + unix.NAME_MAX + 1
)

type fileWatch struct {
	events *os.File
}

func watchFile(
	path string,
) (
	watched watch,
	err error,
) {
	directory := filepath.Dir(path)
	descriptor, err := unix.InotifyInit1(unix.IN_NONBLOCK | unix.IN_CLOEXEC)
	if err != nil {
		return nil, fmt.Errorf("create inotify: %w", err)
	}
	if _, err = unix.InotifyAddWatch(descriptor, directory, entryChanges); err != nil {
		return nil, errors.Join(fmt.Errorf("watch %s: %w", directory, err), unix.Close(descriptor))
	}
	return &fileWatch{events: os.NewFile(uintptr(descriptor), "inotify")}, nil
}

func (w *fileWatch) Wait() (err error) {
	if _, err = w.events.Read(make([]byte, eventRoom)); err != nil {
		return fmt.Errorf("read inotify: %w", err)
	}
	return nil
}

func (w *fileWatch) Close() (err error) {
	if err = w.events.Close(); err != nil {
		return fmt.Errorf("close inotify: %w", err)
	}
	return nil
}
