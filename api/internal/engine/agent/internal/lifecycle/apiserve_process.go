package lifecycle

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

const serveExitBound = 5 * time.Second

type ApiserveProcess struct {
	cmd    *exec.Cmd
	exited chan struct{}
}

func ForkApiserve(
	bin port.BinPath,
	argv []string,
) (
	process *ApiserveProcess,
	stdio protocol.JSONRPCStdio,
	err error,
) {
	if len(argv) == 0 {
		return nil, protocol.JSONRPCStdio{}, errors.New("lifecycle: api transport: empty serve argv")
	}
	executable := bin.Resolve(argv[0])
	cmd := &exec.Cmd{Path: executable, Args: append([]string{executable}, argv[1:]...)}
	ownProcessGroup(cmd)
	stdio, err = protocol.StartServe(cmd)
	if err != nil {
		return nil, protocol.JSONRPCStdio{}, fmt.Errorf("lifecycle: api transport: start %s: %w", argv[0], err)
	}
	return reapApiserve(cmd), stdio, nil
}

func reapApiserve(
	cmd *exec.Cmd,
) (
	process *ApiserveProcess,
) {
	process = &ApiserveProcess{cmd: cmd, exited: make(chan struct{})}
	go func() {
		if err := cmd.Wait(); err != nil {
			slog.Debug("lifecycle: api transport: serve exited", "err", err)
		}
		close(process.exited)
	}()
	return process
}

func (p *ApiserveProcess) Exited() <-chan struct{} {
	return p.exited
}

func (p *ApiserveProcess) Kill() {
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

func (p *ApiserveProcess) awaitExit() {
	select {
	case <-p.exited:
	case <-time.After(serveExitBound):
	}
}
