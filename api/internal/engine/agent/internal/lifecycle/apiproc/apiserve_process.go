package apiproc

import (
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"syscall"
	"time"
)

type apiserveProcess struct {
	cmd    *exec.Cmd
	exited chan struct{}
}

func reapApiserve(
	cmd *exec.Cmd,
) (
	process *apiserveProcess,
) {
	reaped := &apiserveProcess{cmd: cmd, exited: make(chan struct{})}
	go func() {
		if err := cmd.Wait(); err != nil {
			slog.Debug("lifecycle: api transport: serve exited", "err", err)
		}
		close(reaped.exited)
	}()
	return reaped
}

func (p *apiserveProcess) Kill() {
	if p.cmd.Process == nil {
		return
	}
	if signalGroup(p.cmd.Process, syscall.SIGTERM) == nil {
		p.awaitExit()
	}
	err := signalGroup(p.cmd.Process, syscall.SIGKILL)
	gone := errors.Is(err, os.ErrProcessDone) || errors.Is(err, syscall.ESRCH)
	if err != nil && !gone {
		slog.Warn("lifecycle: api transport: kill serve", "pid", p.cmd.Process.Pid, "err", err)
	}
	p.awaitExit()
}

func (p *apiserveProcess) awaitExit() {
	select {
	case <-p.exited:
	case <-time.After(serveExitBound):
	}
}
