package await

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"

	"golang.org/x/sys/unix"
)

func AwaitExit(
	timeout time.Duration,
	members []reap.Member,
) (
	err error,
) {
	deadline := time.Now().Add(timeout)
	watched := make([]reap.Member, 0, len(members))
	fds := make([]unix.PollFd, 0, len(members))
	opened := make([]int, 0, len(members))
	defer func() { err = errors.Join(err, closeAll(opened)) }()
	for _, member := range members {
		fd, openErr := unix.PidfdOpen(member.PID, 0)
		if errors.Is(openErr, unix.ESRCH) {
			continue
		}
		if openErr != nil {
			return fmt.Errorf("await exit %d: pidfd: %w", member.PID, openErr)
		}
		opened = append(opened, fd)
		pollFd, convertErr := pollDescriptor(fd)
		if convertErr != nil {
			return fmt.Errorf("await exit %d: %w", member.PID, convertErr)
		}
		watched = append(watched, member)
		fds = append(fds, pollFd)
	}
	return waitForExit(deadline, watched, fds)
}

func waitForExit(
	deadline time.Time,
	watched []reap.Member,
	fds []unix.PollFd,
) error {
	for len(watched) > 0 {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return &reap.LeftoverError{Members: watched}
		}
		if _, err := unix.Poll(fds, int(remaining.Milliseconds())+1); err != nil && !errors.Is(err, unix.EINTR) {
			return fmt.Errorf("await exit: poll: %w", err)
		}
		watched, fds = dropExited(watched, fds)
	}
	return nil
}

func pollDescriptor(
	fd int,
) (
	pollFd unix.PollFd,
	err error,
) {
	if fd < 0 || fd > math.MaxInt32 {
		return unix.PollFd{}, fmt.Errorf("pidfd %d out of range", fd)
	}
	return unix.PollFd{Fd: int32(fd), Events: unix.POLLIN}, nil
}

func closeAll(
	fds []int,
) error {
	var errs []error
	for _, fd := range fds {
		errs = append(errs, unix.Close(fd))
	}
	return errors.Join(errs...)
}

func dropExited(
	members []reap.Member,
	fds []unix.PollFd,
) (
	[]reap.Member,
	[]unix.PollFd,
) {
	liveMembers := members[:0]
	liveFds := fds[:0]
	for i, fd := range fds {
		if fd.Revents != 0 {
			continue
		}
		liveMembers = append(liveMembers, members[i])
		liveFds = append(liveFds, fd)
	}
	return liveMembers, liveFds
}
