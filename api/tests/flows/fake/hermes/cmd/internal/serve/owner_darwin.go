package serve

import (
	"context"
	"errors"
	"syscall"

	"golang.org/x/sys/unix"
)

const wakeIdent = 1

func untilOwnerExits(
	ctx context.Context,
	pid int,
) (
	context.Context,
	context.CancelFunc,
) {
	ctx, cancel := context.WithCancel(ctx)
	kq, err := unix.Kqueue()
	if err != nil {
		return ctx, cancel
	}
	changes := []unix.Kevent_t{
		{
			Ident:  uint64(max(pid, 0)),
			Filter: unix.EVFILT_PROC,
			Flags:  unix.EV_ADD | unix.EV_ONESHOT,
			Fflags: unix.NOTE_EXIT,
		},
		{
			Ident:  wakeIdent,
			Filter: unix.EVFILT_USER,
			Flags:  unix.EV_ADD | unix.EV_CLEAR,
		},
	}
	_, err = unix.Kevent(kq, changes, nil, nil)
	if errors.Is(err, syscall.ESRCH) {
		cancel()
	}
	if err != nil {
		closeQueue(kq)
		return ctx, cancel
	}
	context.AfterFunc(ctx, func() { wake(kq) })
	go func() {
		defer cancel()
		defer closeQueue(kq)
		waitEvent(kq)
	}()
	return ctx, cancel
}

func wake(
	kq int,
) {
	trigger := []unix.Kevent_t{{
		Ident:  wakeIdent,
		Filter: unix.EVFILT_USER,
		Fflags: unix.NOTE_TRIGGER,
	}}
	if _, err := unix.Kevent(kq, trigger, nil, nil); err != nil {
		return
	}
}

func closeQueue(
	kq int,
) {
	if err := unix.Close(kq); err != nil {
		return
	}
}

func waitEvent(
	kq int,
) {
	events := make([]unix.Kevent_t, 1)
	for {
		n, err := unix.Kevent(kq, nil, events, nil)
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		if err != nil || n > 0 {
			return
		}
	}
}
