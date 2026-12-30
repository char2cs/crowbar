package identity

import (
	"errors"
	"fmt"
	"slices"

	"golang.org/x/sys/unix"
)

const bootTimeName = "kern.boottime"

func BootID() (
	boot string,
	err error,
) {
	stamp, err := unix.SysctlTimeval(bootTimeName)
	if err != nil {
		return "", fmt.Errorf("orphan: read boot time: %w", err)
	}
	return fmt.Sprintf(stampLabel, stamp.Sec, stamp.Usec), nil
}

const processByPID = "kern.proc.pid"

func startTime(
	pid int,
) (
	start string,
	alive bool,
	err error,
) {
	info, err := unix.SysctlKinfoProc(processByPID, pid)
	if slices.ContainsFunc(endedAnswers(), func(answer error) bool { return errors.Is(err, answer) }) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("orphan: read process %d: %w", pid, err)
	}
	stamp := info.Proc.P_starttime
	return Stamp(stamp), true, nil
}

func Stamp(
	at unix.Timeval,
) (
	stamp string,
) {
	return fmt.Sprintf(stampLabel, at.Sec, at.Usec)
}

func endedAnswers() []error {
	return []error{unix.EIO, unix.ENOENT, unix.ESRCH}
}
