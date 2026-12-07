package shell

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

const (
	logMode      = 0o600
	logOpenFlags = os.O_CREATE | os.O_WRONLY | os.O_APPEND
)

type Process struct {
	cmd    *exec.Cmd
	log    *os.File
	exited chan struct{}
	result error
}

func StartProcess(
	spec ProcessSpec,
) (
	process *Process,
	err error,
) {
	log, err := os.OpenFile(spec.Log, logOpenFlags, logMode)
	if err != nil {
		return nil, fmt.Errorf("start shell: open log: %w", err)
	}
	cmd := &exec.Cmd{
		Path:        spec.Path,
		Args:        []string{spec.Path},
		Dir:         spec.Dir,
		Env:         spec.Env,
		Stdout:      log,
		Stderr:      log,
		SysProcAttr: &syscall.SysProcAttr{Setpgid: true},
	}
	if err = cmd.Start(); err != nil {
		return nil, errors.Join(fmt.Errorf("start shell: %w", err), log.Close())
	}
	process = &Process{cmd: cmd, log: log, exited: make(chan struct{})}
	go process.reap()
	return process, nil
}

func (p *Process) reap() {
	defer close(p.exited)
	p.result = errors.Join(p.cmd.Wait(), p.log.Close())
}

func (p *Process) Result() error {
	<-p.exited
	return p.result
}

func (p *Process) Exited() <-chan struct{} {
	return p.exited
}

func (p *Process) Wait(
	ctx context.Context,
) error {
	select {
	case <-p.exited:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("wait for shell exit: %w", context.Cause(ctx))
	}
}

func (p *Process) Kill() error {
	err := syscall.Kill(-p.cmd.Process.Pid, syscall.SIGKILL)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("kill shell group: %w", err)
	}
	return nil
}
