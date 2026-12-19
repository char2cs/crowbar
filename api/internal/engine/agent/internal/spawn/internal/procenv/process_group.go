package procenv

import (
	"os"
	osexec "os/exec"
	"syscall"

	"golang.org/x/sys/unix"
)

func IsolateProcessGroup(
	cmd *osexec.Cmd,
) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func KillProcessTree(
	proc *os.Process,
) error {
	if proc == nil {
		return os.ErrProcessDone
	}
	if err := unix.Kill(-proc.Pid, syscall.SIGKILL); err == nil {
		return nil
	}
	return proc.Kill()
}
