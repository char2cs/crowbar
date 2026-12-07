package session

import (
	"fmt"

	"golang.org/x/sys/unix"
)

func ptyForegroundPgid(fd uintptr) (
	int,
	error,
) {
	pgid, err := unix.IoctlGetInt(int(fd), unix.TIOCGPGRP)
	if err != nil {
		return 0, fmt.Errorf("session: foreground pgid: %w", err)
	}
	return pgid, nil
}
