package family

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/unix"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
)

func Await(
	members []identity.Process,
	stop <-chan struct{},
) (
	err error,
) {
	queue, err := unix.Kqueue()
	if err != nil {
		return fmt.Errorf("orphan: await: %w", err)
	}
	unix.CloseOnExec(queue)
	woken, wake, err := os.Pipe()
	if err != nil {
		return errors.Join(fmt.Errorf("orphan: await: %w", err), unix.Close(queue))
	}
	released := make(chan error, 1)
	finished := make(chan struct{})
	go func() {
		select {
		case <-stop:
		case <-finished:
		}
		released <- wake.Close()
	}()
	err = awaitOn(queue, int(woken.Fd()), members)
	close(finished)
	return errors.Join(err, <-released, woken.Close(), unix.Close(queue))
}

func awaitOn(
	queue int,
	woken int,
	members []identity.Process,
) (
	err error,
) {
	stopped := unix.Kevent_t{Ident: uint64(woken), Filter: unix.EVFILT_READ, Flags: unix.EV_ADD}
	if _, err = unix.Kevent(queue, []unix.Kevent_t{stopped}, nil, nil); err != nil {
		return fmt.Errorf("orphan: await: %w", err)
	}
	pending, err := watched(queue, members)
	for err == nil && pending > 0 {
		pending, err = next(queue, pending)
	}
	return err
}

func watched(
	queue int,
	members []identity.Process,
) (
	pending int,
	err error,
) {
	for _, member := range members {
		ends := unix.Kevent_t{Ident: uint64(member.Group), Filter: unix.EVFILT_PROC, Flags: unix.EV_ADD | unix.EV_ONESHOT, Fflags: unix.NOTE_EXIT}
		_, err = unix.Kevent(queue, []unix.Kevent_t{ends}, nil, nil)
		if errors.Is(err, unix.ESRCH) {
			continue
		}
		if err != nil {
			return pending, fmt.Errorf("orphan: watch process %d: %w", member.Group, err)
		}
		pending++
	}
	return pending, nil
}

func next(
	queue int,
	pending int,
) (
	left int,
	err error,
) {
	events := []unix.Kevent_t{{}}
	_, err = unix.Kevent(queue, nil, events, nil)
	if errors.Is(err, unix.EINTR) {
		return pending, nil
	}
	if err != nil {
		return pending, fmt.Errorf("orphan: await: %w", err)
	}
	if events[0].Filter == unix.EVFILT_READ {
		return 0, nil
	}
	return pending - 1, nil
}
