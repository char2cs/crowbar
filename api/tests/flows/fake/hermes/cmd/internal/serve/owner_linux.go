package serve

import (
	"context"
	"errors"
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
	waited := false
	if raw.Read(func(uintptr) bool {
		ready := waited
		waited = true
		return ready
	}) != nil {
		return
	}
}

func releaseOwner(
	pidfd *os.File,
) {
	if err := pidfd.Close(); err != nil {
		return
	}
}
