package tty

import (
	"math"
	"os"

	"golang.org/x/sys/unix"
)

func Ready(
	ptmx *os.File,
) (ready bool) {
	conn, err := ptmx.SyscallConn()
	if err != nil {
		return false
	}
	err = conn.Control(func(fd uintptr) {
		if fd > math.MaxInt32 {
			return
		}
		waiting := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		count, pollErr := unix.Poll(waiting, 0)
		ready = pollErr == nil && count > 0 && waiting[0].Revents&unix.POLLIN != 0
	})
	return err == nil && ready
}
