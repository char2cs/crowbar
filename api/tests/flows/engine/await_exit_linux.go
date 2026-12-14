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
	fd, err := unix.PidfdOpen(pid, 0)
	if errors.Is(err, unix.ESRCH) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("await exit %d: pidfd: %w", pid, err)
	}
	defer func() { _ = unix.Close(fd) }()
	for ctx.Err() == nil {
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		ready, err := unix.Poll(fds, pollSlice)
		if err != nil && !errors.Is(err, unix.EINTR) {
			return fmt.Errorf("await exit %d: poll: %w", pid, err)
		}
		if ready > 0 {
			return nil
		}
	}
	return fmt.Errorf("await exit %d: %w", pid, ctx.Err())
}
