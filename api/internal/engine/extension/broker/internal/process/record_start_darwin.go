//go:build darwin

package process

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"
)

const processByPID = "kern.proc.pid"

func startTime(
	pid int,
) (
	start string,
	alive bool,
	err error,
) {
	info, err := unix.SysctlKinfoProc(processByPID, pid)
	if errors.Is(err, unix.ENOENT) || errors.Is(err, unix.ESRCH) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("process: read process %d: %w", pid, err)
	}
	stamp := info.Proc.P_starttime
	return fmt.Sprintf(stampLabel, stamp.Sec, stamp.Usec), true, nil
}
