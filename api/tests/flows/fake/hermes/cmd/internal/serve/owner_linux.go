package serve

import (
	"context"
	"errors"
	"math"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

func untilOwnerExits(
	ctx context.Context,
	pid int,
) (
	context.Context,
	context.CancelFunc,
) {
	ctx, cancel := context.WithCancel(ctx)
	fd, err := unix.PidfdOpen(pid, unix.PIDFD_NONBLOCK)
	if errors.Is(err, syscall.ESRCH) {
		cancel()
	}
	if err != nil {
		return ctx, cancel
	}
	pidfd := os.NewFile(uintptr(fd), "owner")
	context.AfterFunc(ctx, func() { releaseOwner(pidfd) })
	go func() {
		defer cancel()
		waitReadable(pidfd)
	}()
	return ctx, cancel
}

func waitReadable(
	pidfd *os.File,
) {
	raw, err := pidfd.SyscallConn()
	if err != nil {
		return
	}
	if raw.Read(hasExited) != nil {
		return
	}
}

func hasExited(
	pidfd uintptr,
) bool {
	if pidfd > math.MaxInt32 {
		return true
	}
	ready, err := unix.Poll([]unix.PollFd{{Fd: int32(pidfd), Events: unix.POLLIN}}, 0)
	return err == nil && ready > 0
}

func releaseOwner(
	pidfd *os.File,
) {
	if err := pidfd.Close(); err != nil {
		return
	}
}
