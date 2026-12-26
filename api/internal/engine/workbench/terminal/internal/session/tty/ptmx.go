package tty

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"golang.org/x/sys/unix"
)

func pollable(
	blocking *os.File,
) (
	*os.File,
	error,
) {
	defer Close(blocking)
	conn, err := blocking.SyscallConn()
	if err != nil {
		return nil, fmt.Errorf("tty: pty conn: %w", err)
	}
	var dupFd int
	var dupErr error
	if err := conn.Control(func(fd uintptr) { dupFd, dupErr = dupNonblocking(int(fd)) }); err != nil {
		return nil, fmt.Errorf("tty: pty control: %w", err)
	}
	if dupErr != nil {
		return nil, dupErr
	}
	return os.NewFile(uintptr(dupFd), blocking.Name()), nil
}

func dupNonblocking(
	fd int,
) (
	dup int,
	err error,
) {
	dup, err = unix.FcntlInt(uintptr(fd), unix.F_DUPFD_CLOEXEC, 0)
	if err != nil {
		return 0, fmt.Errorf("tty: pty dup: %w", err)
	}
	if err := unix.SetNonblock(dup, true); err != nil {
		return 0, errors.Join(fmt.Errorf("tty: pty nonblock: %w", err), unix.Close(dup))
	}
	return dup, nil
}

func Resize(
	ptmx *os.File,
	cols uint16,
	rows uint16,
) error {
	conn, err := ptmx.SyscallConn()
	if err != nil {
		return fmt.Errorf("tty: pty conn: %w", err)
	}
	var ioctlErr error
	size := &unix.Winsize{Col: cols, Row: rows}
	if err := conn.Control(func(fd uintptr) { ioctlErr = unix.IoctlSetWinsize(int(fd), unix.TIOCSWINSZ, size) }); err != nil {
		return fmt.Errorf("tty: pty control: %w", err)
	}
	if ioctlErr != nil {
		return fmt.Errorf("tty: pty winsize: %w", ioctlErr)
	}
	return nil
}

func Close(
	ptmx *os.File,
) {
	if err := ptmx.Close(); err != nil && !errors.Is(err, os.ErrClosed) {
		slog.Warn("terminal: close pty", "err", err)
	}
}
