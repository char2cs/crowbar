package session

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

func ptyForegroundPgid(
	ptmx *os.File,
) (
	pgid int,
	err error,
) {
	conn, err := ptmx.SyscallConn()
	if err != nil {
		return 0, fmt.Errorf("session: foreground pgid: %w", err)
	}
	var ioctlErr error
	if err := conn.Control(func(fd uintptr) { pgid, ioctlErr = unix.IoctlGetInt(int(fd), unix.TIOCGPGRP) }); err != nil {
		return 0, fmt.Errorf("session: foreground pgid: %w", err)
	}
	if ioctlErr != nil {
		return 0, fmt.Errorf("session: foreground pgid: %w", ioctlErr)
	}
	return pgid, nil
}
