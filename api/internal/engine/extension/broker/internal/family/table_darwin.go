package family

import (
	"errors"
	"fmt"

	"golang.org/x/sys/unix"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
)

const (
	everyProcess = "kern.proc.all"
	zombieState  = 5
)

func table() (
	rows []row,
	err error,
) {
	found, err := unix.SysctlKinfoProcSlice(everyProcess)
	if err != nil {
		return nil, fmt.Errorf("orphan: list processes: %w", err)
	}
	for _, info := range found {
		rows, err = appended(rows, info)
		if err != nil {
			return nil, err
		}
	}
	return rows, nil
}

func appended(
	rows []row,
	info unix.KinfoProc,
) (
	grown []row,
	err error,
) {
	pid := int(info.Proc.P_pid)
	session, err := unix.Getsid(pid)
	if errors.Is(err, unix.ESRCH) {
		return rows, nil
	}
	if err != nil {
		return nil, fmt.Errorf("orphan: session of %d: %w", pid, err)
	}
	return append(rows, row{
		pid:     pid,
		parent:  int(info.Eproc.Ppid),
		session: session,
		start:   identity.Stamp(info.Proc.P_starttime),
		zombie:  info.Proc.P_stat == zombieState,
	}), nil
}
