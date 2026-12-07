package server

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"sync"

	"github.com/char2cs/crowbar/api/internal/core/safego"
)

const reapTask = "lsp.server.reap"

type processTransport struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	onExit func()

	closeOnce sync.Once
	reaped    chan struct{}
	mu        sync.Mutex
	closing   bool
}

func newProcessTransport(
	cmd *exec.Cmd,
	onExit func(),
) (
	transport io.ReadWriteCloser,
	err error,
) {
	process := &processTransport{
		cmd:    cmd,
		onExit: onExit,
		reaped: make(chan struct{}),
	}
	if err = process.start(); err != nil {
		return nil, err
	}
	transport = process
	return transport, nil
}

func (t *processTransport) start() error {
	stdin, err := t.cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("process: stdin: %w", err)
	}
	stdout, err := t.cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("process: stdout: %w", err)
	}
	if err := t.cmd.Start(); err != nil {
		return fmt.Errorf("process: start: %w", err)
	}
	t.stdin = stdin
	t.stdout = stdout
	safego.Go(reapTask, t.reap)
	return nil
}

func (t *processTransport) Read(
	p []byte,
) (
	int,
	error,
) {
	return t.stdout.Read(p)
}

func (t *processTransport) Write(
	p []byte,
) (
	int,
	error,
) {
	return t.stdin.Write(p)
}

func (t *processTransport) reap() {
	waitErr := t.cmd.Wait()
	close(t.reaped)

	t.mu.Lock()
	deliberate := t.closing
	t.mu.Unlock()
	if deliberate {
		t.reportDeliberateExit(waitErr)
		return
	}
	t.reportExit(waitErr)
	if t.onExit != nil {
		t.onExit()
	}
}

func (t *processTransport) reportDeliberateExit(
	waitErr error,
) {
	var exitErr *exec.ExitError
	if errors.As(waitErr, &exitErr) {
		return
	}
	t.reportExit(waitErr)
}

func (t *processTransport) reportExit(
	waitErr error,
) {
	if waitErr == nil {
		return
	}
	slog.Warn("lsp: language server exited", "cmd", t.cmd.Path, "err", waitErr)
}

func (t *processTransport) Close() (
	err error,
) {
	t.closeOnce.Do(func() {
		t.mu.Lock()
		t.closing = true
		t.mu.Unlock()

		err = errors.Join(gone("close stdin", t.stdin.Close()), gone("close stdout", t.stdout.Close()))
		if t.cmd.Process != nil {
			err = errors.Join(err, gone("kill", t.cmd.Process.Kill()))
		}
	})
	<-t.reaped
	return err
}

func gone(
	op string,
	err error,
) error {
	alreadyGone := errors.Is(err, os.ErrClosed) || errors.Is(err, os.ErrProcessDone)
	if err == nil || alreadyGone {
		return nil
	}
	return fmt.Errorf("process: %s: %w", op, err)
}

func closeLogged(
	what string,
	c io.Closer,
) {
	if err := c.Close(); err != nil {
		slog.Warn("lsp: "+what, "err", err)
	}
}
