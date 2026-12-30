package family

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
)

const (
	forever    = -1
	wakeEnds   = 2
	wakeMarker = 1
)

func Await(
	members []identity.Process,
	stop <-chan struct{},
) (
	err error,
) {
	poller, err := unix.EpollCreate1(unix.EPOLL_CLOEXEC)
	if err != nil {
		return fmt.Errorf("orphan: await: %w", err)
	}
	wake := make([]int, wakeEnds)
	if err = unix.Pipe2(wake, unix.O_CLOEXEC); err != nil {
		return errors.Join(fmt.Errorf("orphan: await: %w", err), unix.Close(poller))
	}
	released := make(chan error, 1)
	finished := make(chan struct{})
	go func() {
		select {
		case <-stop:
		case <-finished:
		}
		released <- unix.Close(wake[1])
	}()
	err = awaitOn(poller, wake[0], members)
	close(finished)
	return errors.Join(err, <-released, unix.Close(wake[0]), unix.Close(poller))
}

func awaitOn(
	poller int,
	woken int,
	members []identity.Process,
) (
	err error,
) {
	stopped := &unix.EpollEvent{Events: unix.EPOLLIN, Fd: wakeMarker}
	if err = unix.EpollCtl(poller, unix.EPOLL_CTL_ADD, woken, stopped); err != nil {
		return fmt.Errorf("orphan: await: %w", err)
	}
	handles, err := watched(poller, members)
	pending := len(handles)
	for err == nil && pending > 0 {
		pending, err = next(poller, pending)
	}
	for _, handle := range handles {
		err = errors.Join(err, unix.Close(handle))
	}
	return err
}

func watched(
	poller int,
	members []identity.Process,
) (
	handles []int,
	err error,
) {
	for _, member := range members {
		handle, err := unix.PidfdOpen(member.Group, 0)
		if errors.Is(err, unix.ESRCH) {
			continue
		}
		if err != nil {
			return handles, fmt.Errorf("orphan: open process %d: %w", member.Group, err)
		}
		handles = append(handles, handle)
		ends := &unix.EpollEvent{Events: unix.EPOLLIN | unix.EPOLLONESHOT}
		if err = unix.EpollCtl(poller, unix.EPOLL_CTL_ADD, handle, ends); err != nil {
			return handles, fmt.Errorf("orphan: watch process %d: %w", member.Group, err)
		}
	}
	return handles, nil
}

func next(
	poller int,
	pending int,
) (
	left int,
	err error,
) {
	events := []unix.EpollEvent{{}}
	count, err := unix.EpollWait(poller, events, forever)
	if errors.Is(err, unix.EINTR) {
		return pending, nil
	}
	if err != nil {
		return pending, fmt.Errorf("orphan: await: %w", err)
	}
	if count > 0 && events[0].Fd == wakeMarker {
		return 0, nil
	}
	return pending - count, nil
}
