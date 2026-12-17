package extkit

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"time"
)

const (
	serveCommand   = "serve"
	hostFlag       = "--host"
	hostUnix       = "unix://"
	logOpenFlags   = os.O_CREATE | os.O_WRONLY | os.O_APPEND
	readyTimeout   = 30 * time.Second
	stopTimeout    = 10 * time.Second
	pipeDrain      = 2 * time.Second
	KillExitCode   = 137
	notExitedCode  = -1
	slowStopFormat = "extkit: engine outlived SIGTERM for %s and was killed\n"
)

var ErrExitedEarly = errors.New("extkit: engine exited before it was ready")

type HarnessEngine struct {
	cmd     *exec.Cmd
	log     *os.File
	address string
	exited  chan struct{}
	waitErr error
}

func Start(
	ctx context.Context,
	binary string,
	home HarnessHome,
) (
	engine *HarnessEngine,
	err error,
) {
	log, err := os.OpenFile(home.LogPath(), logOpenFlags, fileMode)
	if err != nil {
		return nil, fmt.Errorf("start engine: open log: %w", err)
	}
	ready := newHarnessReadyWriter()
	engine = &HarnessEngine{log: log, exited: make(chan struct{})}
	engine.cmd = &exec.Cmd{
		Path:        binary,
		Args:        []string{binary, serveCommand, hostFlag, hostUnix},
		Dir:         home.Root,
		Env:         home.Env(nil),
		Stdout:      io.MultiWriter(log, ready),
		Stderr:      log,
		SysProcAttr: &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL},
		WaitDelay:   pipeDrain,
	}
	started := make(chan error, 1)
	go engine.run(started)
	if err = <-started; err != nil {
		return nil, errors.Join(fmt.Errorf("start engine: %w", err), log.Close())
	}
	if err = engine.awaitReady(ctx, ready); err != nil {
		return nil, errors.Join(err, engine.kill())
	}
	return engine, nil
}

func (e *HarnessEngine) Address() string {
	return e.address
}

func (e *HarnessEngine) Exited() <-chan struct{} {
	return e.exited
}

func (e *HarnessEngine) ExitCode() int {
	select {
	case <-e.exited:
		return e.cmd.ProcessState.ExitCode()
	default:
		return notExitedCode
	}
}

func (e *HarnessEngine) Stop(
	ctx context.Context,
) error {
	if err := e.cmd.Process.Signal(syscall.SIGTERM); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return fmt.Errorf("stop engine: SIGTERM: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, stopTimeout)
	defer cancel()
	select {
	case <-e.exited:
		return e.exitError()
	case <-ctx.Done():
		return errors.Join(e.kill(), e.recordSlowStop())
	}
}

func (e *HarnessEngine) awaitReady(
	ctx context.Context,
	ready *harnessReadyWriter,
) error {
	ctx, cancel := context.WithTimeout(ctx, readyTimeout)
	defer cancel()
	select {
	case e.address = <-ready.Address():
		return nil
	case <-e.exited:
		return errors.Join(fmt.Errorf("start engine: %w", ErrExitedEarly), e.waitErr)
	case <-ctx.Done():
		return fmt.Errorf("start engine: wait ready: %w", ctx.Err())
	}
}

func (e *HarnessEngine) exitError() error {
	if e.waitErr == nil {
		return nil
	}
	return fmt.Errorf("stop engine: exit: %w", e.waitErr)
}

func (e *HarnessEngine) kill() error {
	err := syscall.Kill(-e.cmd.Process.Pid, syscall.SIGKILL)
	<-e.exited
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}

func (e *HarnessEngine) recordSlowStop() (
	err error,
) {
	log, err := os.OpenFile(e.log.Name(), logOpenFlags, fileMode)
	if err != nil {
		return fmt.Errorf("record slow stop: %w", err)
	}
	defer func() { err = errors.Join(err, log.Close()) }()
	if _, err = fmt.Fprintf(log, slowStopFormat, stopTimeout); err != nil {
		return fmt.Errorf("record slow stop: %w", err)
	}
	return nil
}

func (e *HarnessEngine) run(
	started chan<- error,
) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	err := e.cmd.Start()
	started <- err
	if err != nil {
		return
	}
	e.waitErr = errors.Join(e.cmd.Wait(), e.log.Close())
	close(e.exited)
}
