package session

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

func pollablePTY(
	blocking *os.File,
) (
	*os.File,
	error,
) {
	defer closePTY(blocking)
	conn, err := blocking.SyscallConn()
	if err != nil {
		return nil, fmt.Errorf("session: pty conn: %w", err)
	}
	var dupFd int
	var dupErr error
	if err := conn.Control(func(fd uintptr) { dupFd, dupErr = dupNonblocking(int(fd)) }); err != nil {
		return nil, fmt.Errorf("session: pty control: %w", err)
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
		return 0, fmt.Errorf("session: pty dup: %w", err)
	}
	if err := unix.SetNonblock(dup, true); err != nil {
		return 0, errors.Join(fmt.Errorf("session: pty nonblock: %w", err), unix.Close(dup))
	}
	return dup, nil
}

func setWinsize(
	ptmx *os.File,
	cols uint16,
	rows uint16,
) error {
	conn, err := ptmx.SyscallConn()
	if err != nil {
		return fmt.Errorf("session: pty conn: %w", err)
	}
	var ioctlErr error
	size := &unix.Winsize{Col: cols, Row: rows}
	if err := conn.Control(func(fd uintptr) { ioctlErr = unix.IoctlSetWinsize(int(fd), unix.TIOCSWINSZ, size) }); err != nil {
		return fmt.Errorf("session: pty control: %w", err)
	}
	if ioctlErr != nil {
		return fmt.Errorf("session: pty winsize: %w", ioctlErr)
	}
	return nil
}
