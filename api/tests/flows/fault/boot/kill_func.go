package boot

import (
	"fmt"
	"syscall"

	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
)

type KillFunc func(pgid int) error

func KillGroup(
	pgid int,
) error {
	return reap.KillGroup(pgid)
}

func KillProcess(
	pid int,
) error {
	if err := syscall.Kill(pid, syscall.SIGKILL); err != nil {
		return fmt.Errorf("kill process %d: %w", pid, err)
	}
	return nil
}
