package engine

import (
	"errors"
	"fmt"
	"time"

	"golang.org/x/sys/unix"
)

func AwaitExit(
	timeout time.Duration,
	members []Member,
) error {
	deadline := time.Now().Add(timeout)
	watched := make([]Member, 0, len(members))
	fds := make([]unix.PollFd, 0, len(members))
	defer func() {
		for _, fd := range fds {
			_ = unix.Close(int(fd.Fd))
		}
	}()
	for _, member := range members {
		fd, err := unix.PidfdOpen(member.PID, 0)
		if errors.Is(err, unix.ESRCH) {
			continue
		}
		if err != nil {
			return fmt.Errorf("await exit %d: pidfd: %w", member.PID, err)
		}
		watched = append(watched, member)
		fds = append(fds, unix.PollFd{Fd: int32(fd), Events: unix.POLLIN})
	}
	for len(watched) > 0 {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return &LeftoverError{Members: watched}
		}
		if _, err := unix.Poll(fds, int(remaining.Milliseconds())+1); err != nil && !errors.Is(err, unix.EINTR) {
			return fmt.Errorf("await exit: poll: %w", err)
		}
		watched, fds = dropExited(watched, fds)
	}
	return nil
}

func dropExited(
	members []Member,
	fds []unix.PollFd,
) (
	[]Member,
	[]unix.PollFd,
) {
	liveMembers := members[:0]
	liveFds := fds[:0]
	for i, fd := range fds {
		if fd.Revents == 0 {
			liveMembers = append(liveMembers, members[i])
			liveFds = append(liveFds, fd)
			continue
		}
		_ = unix.Close(int(fd.Fd))
	}
	return liveMembers, liveFds
}
