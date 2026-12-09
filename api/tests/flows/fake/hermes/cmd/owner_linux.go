//go:build linux

package main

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
	stop := context.AfterFunc(ctx, func() { closeOrCancel(pidfd, cancel) })
	go func() {
		defer cancel()
		defer stop()
		waitReadable(pidfd)
	}()
	return ctx, cancel
}

func closeOrCancel(
	pidfd *os.File,
	cancel context.CancelFunc,
) {
	if pidfd.Close() != nil {
		cancel()
	}
}

func waitReadable(
	pidfd *os.File,
) {
	raw, err := pidfd.SyscallConn()
	if err != nil {
		return
	}
	waited := false
	if err = raw.Read(func(uintptr) bool {
		ready := waited
		waited = true
		return ready
	}); err != nil {
		return
	}
}
