package alarm

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/alarm/internal/clockset"
)

const (
	closeIdent = 1
	timerIdent = 2
	noticeSize = 4
)

type kqueue struct {
	queue  int
	notice int
	cancel func() error
	use    sync.Mutex
	closed bool
}

func open() (
	opened kernel,
	err error,
) {
	notice, cancel, err := clockset.Watch()
	if err != nil {
		return nil, fmt.Errorf("hear the clock being set: %w", err)
	}
	return openKqueue(notice, cancel)
}

func openKqueue(
	notice int,
	cancel func() error,
) (
	opened *kqueue,
	err error,
) {
	queue, err := unix.Kqueue()
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create kqueue: %w", err), cancel())
	}
	unix.CloseOnExec(queue)
	watched := []unix.Kevent_t{
		{Ident: closeIdent, Filter: unix.EVFILT_USER, Flags: unix.EV_ADD},
		{Ident: uint64(notice), Filter: unix.EVFILT_READ, Flags: unix.EV_ADD},
	}
	if _, err = unix.Kevent(queue, watched, nil, nil); err != nil {
		return nil, errors.Join(fmt.Errorf("watch kqueue: %w", err), unix.Close(queue), cancel())
	}
	return &kqueue{queue: queue, notice: notice, cancel: cancel}, nil
}

func (k *kqueue) Set(
	at time.Time,
) (err error) {
	moment := unix.Kevent_t{
		Ident:  timerIdent,
		Filter: unix.EVFILT_TIMER,
		Flags:  unix.EV_ADD | unix.EV_ONESHOT,
		Fflags: unix.NOTE_ABSOLUTE | unix.NOTE_NSECONDS | unix.NOTE_MACH_CONTINUOUS_TIME,
		Data:   at.UnixNano(),
	}
	if _, err = unix.Kevent(k.queue, []unix.Kevent_t{moment}, nil, nil); err != nil {
		return fmt.Errorf("set kqueue timer: %w", err)
	}
	return nil
}

func (k *kqueue) Wait() (err error) {
	k.use.Lock()
	defer k.use.Unlock()
	if k.closed {
		return os.ErrClosed
	}
	event, err := k.next()
	if err != nil {
		return err
	}
	if event.Filter == unix.EVFILT_USER {
		return os.ErrClosed
	}
	if event.Filter == unix.EVFILT_READ {
		return k.takeNotice()
	}
	return nil
}

func (k *kqueue) Close() (err error) {
	trigger := unix.Kevent_t{Ident: closeIdent, Filter: unix.EVFILT_USER, Fflags: unix.NOTE_TRIGGER}
	if _, err = unix.Kevent(k.queue, []unix.Kevent_t{trigger}, nil, nil); err != nil {
		return fmt.Errorf("wake kqueue: %w", err)
	}
	k.use.Lock()
	defer k.use.Unlock()
	k.closed = true
	if err = errors.Join(unix.Close(k.queue), k.cancel()); err != nil {
		return fmt.Errorf("close kqueue: %w", err)
	}
	return nil
}

func (k *kqueue) next() (
	event unix.Kevent_t,
	err error,
) {
	events := []unix.Kevent_t{{}}
	_, err = unix.Kevent(k.queue, nil, events, nil)
	for errors.Is(err, unix.EINTR) {
		_, err = unix.Kevent(k.queue, nil, events, nil)
	}
	if err != nil {
		return events[0], fmt.Errorf("wait on kqueue: %w", err)
	}
	return events[0], nil
}

func (k *kqueue) takeNotice() (err error) {
	if _, err = unix.Read(k.notice, make([]byte, noticeSize)); err != nil {
		return fmt.Errorf("read clock notice: %w", err)
	}
	return nil
}
