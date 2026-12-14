package engine

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/sys/unix"
)

func AwaitExit(
	ctx context.Context,
	members []Member,
) error {
	var errs []error
	for _, member := range members {
		if err := awaitPID(ctx, member.PID); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func awaitPID(
	ctx context.Context,
	pid int,
) error {
	queue, err := unix.Kqueue()
	if err != nil {
		return fmt.Errorf("await exit %d: kqueue: %w", pid, err)
	}
	defer func() { _ = unix.Close(queue) }()
	var watch unix.Kevent_t
	unix.SetKevent(&watch, pid, unix.EVFILT_PROC, unix.EV_ADD|unix.EV_ONESHOT)
	watch.Fflags = unix.NOTE_EXIT
	slice := unix.NsecToTimespec(int64(pollSlice) * 1e6)
	events := make([]unix.Kevent_t, 1)
	for ctx.Err() == nil {
		ready, err := unix.Kevent(queue, []unix.Kevent_t{watch}, events, &slice)
		if errors.Is(err, unix.ESRCH) {
			return nil
		}
		if err != nil && !errors.Is(err, unix.EINTR) {
			return fmt.Errorf("await exit %d: kevent: %w", pid, err)
		}
		if ready > 0 {
			return nil
		}
	}
	return fmt.Errorf("await exit %d: %w", pid, ctx.Err())
}
