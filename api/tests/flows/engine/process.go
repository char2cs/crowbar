package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/char2cs/crowbar/api/tests/flows/engine/await"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/health"

	"github.com/char2cs/crowbar/api/tests/flows/engine/internal/owner"
	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
)

const (
	serveCommand = "serve"
	hostFlag     = "--host"
	hostUnix     = "unix://"
	logOpenFlags = os.O_CREATE | os.O_WRONLY | os.O_APPEND
	logTail      = 4096
	slowStopLine = "harness: engine outlived SIGTERM for %s and was killed\n"
)

var ErrExitedEarly = errors.New("engine: exited before it was ready")

type Process struct {
	spec    Spec
	cmd     *exec.Cmd
	log     *os.File
	address string
	tag     string
	exited  chan struct{}
	waitErr error
}

func Start(
	ctx context.Context,
	spec Spec,
) (
	process *Process,
	err error,
) {
	log, err := os.OpenFile(spec.Home.LogPath(), logOpenFlags, stage.FileMode)
	if err != nil {
		return nil, fmt.Errorf("start engine: open log: %w", err)
	}
	ready := health.NewReadyWriter()
	process = &Process{spec: spec, log: log, tag: reap.NewReapTag(), exited: make(chan struct{})}
	process.cmd = serveCommandFor(spec, process.tag, io.MultiWriter(log, ready), log)
	started := make(chan error, 1)
	go process.Run(started)
	if err = <-started; err != nil {
		return nil, errors.Join(fmt.Errorf("start engine: %w", err), log.Close())
	}
	if err = process.awaitReady(ctx, ready); err != nil {
		killed := process.kill(context.WithoutCancel(ctx))
		return nil, errors.Join(err, killed, saidBy(spec.Home.LogPath()))
	}
	return process, nil
}

func serveCommandFor(
	spec Spec,
	tag string,
	stdout io.Writer,
	stderr io.Writer,
) *exec.Cmd {
	return &exec.Cmd{
		Path:        spec.Binary.Path,
		Args:        []string{spec.Binary.Path, serveCommand, hostFlag, spec.HostFlag()},
		Dir:         spec.workingDir(),
		Env:         spec.Home.Env(tagged(spec.Env, tag)),
		Stdout:      stdout,
		Stderr:      stderr,
		SysProcAttr: owner.Group(),
		WaitDelay:   pipeDrain,
	}
}

func tagged(
	env map[string]string,
	tag string,
) map[string]string {
	pairs := maps.Clone(env)
	if pairs == nil {
		pairs = map[string]string{}
	}
	pairs[reap.EnvReapTag] = tag
	return pairs
}

func (p *Process) Address() string {
	return p.address
}

func (p *Process) PID() int {
	return p.cmd.Process.Pid
}

func (p *Process) WaitHealthy(
	ctx context.Context,
) error {
	monitor, err := health.NewHealth(p.address, p.spec.Version, p.spec.Timeouts.Poll)
	if err != nil {
		return fmt.Errorf("wait healthy: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, p.spec.Timeouts.Health)
	defer cancel()
	go func() {
		select {
		case <-p.exited:
			cancel()
		case <-ctx.Done():
		}
	}()
	err = monitor.Wait(ctx)
	if err == nil {
		return nil
	}
	select {
	case <-p.exited:
		return errors.Join(fmt.Errorf("wait healthy: %w", ErrExitedEarly), p.waitErr, err)
	default:
		return err
	}
}

func (p *Process) Stop(
	ctx context.Context,
) error {
	providerErr := provider.VerifyProviders(ctx, p.tag, p.spec.Fakes)
	stopErr := errors.Join(providerErr, p.terminate(ctx))
	members, err := reap.GroupMembers(ctx, p.PID())
	reapErr := p.reapTagged(ctx)
	if err != nil || len(members) == 0 {
		return errors.Join(stopErr, err, reapErr)
	}
	killErr := reap.KillGroup(p.PID())
	awaitErr := await.Exit(p.spec.Timeouts.Stop, members)
	return errors.Join(stopErr, &reap.LeftoverError{Members: members}, killErr, awaitErr, reapErr)
}

func (p *Process) Preserve(
	artifacts stage.Artifacts,
) error {
	return artifacts.KeepFile(sandbox.LogFileName, p.spec.Home.LogPath())
}

func (p *Process) terminate(
	ctx context.Context,
) error {
	if err := p.cmd.Process.Signal(syscall.SIGTERM); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return fmt.Errorf("stop engine: SIGTERM: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, p.spec.Timeouts.Stop)
	defer cancel()
	select {
	case <-p.exited:
		return p.exitError()
	case <-ctx.Done():
		return errors.Join(p.kill(context.WithoutCancel(ctx)), p.recordSlowStop())
	}
}

func (p *Process) recordSlowStop() (
	err error,
) {
	log, err := os.OpenFile(p.spec.Home.LogPath(), logOpenFlags, stage.FileMode)
	if err != nil {
		return fmt.Errorf("record slow stop: %w", err)
	}
	defer func() { err = errors.Join(err, log.Close()) }()
	if _, err = fmt.Fprintf(log, slowStopLine, p.spec.Timeouts.Stop); err != nil {
		return fmt.Errorf("record slow stop: %w", err)
	}
	return nil
}

func (p *Process) exitError() error {
	if p.waitErr == nil {
		return nil
	}
	return fmt.Errorf("stop engine: exit: %w", p.waitErr)
}

func (p *Process) awaitReady(
	ctx context.Context,
	ready *health.ReadyWriter,
) error {
	ctx, cancel := context.WithTimeout(ctx, p.spec.Timeouts.Ready)
	defer cancel()
	if p.spec.Binary.Readiness == daemon.ReadyHealth {
		return p.resolveAddress(ctx)
	}
	select {
	case p.address = <-ready.Address():
		return nil
	case <-p.exited:
		return errors.Join(fmt.Errorf("start engine: %w", ErrExitedEarly), p.waitErr)
	case <-ctx.Done():
		return fmt.Errorf("start engine: wait ready: %w", ctx.Err())
	}
}

func (p *Process) resolveAddress(
	ctx context.Context,
) (
	err error,
) {
	p.address, err = Develop(ctx, p.spec.Binary.Path, p.spec.Home, p.spec.Env)
	return err
}

func (p *Process) kill(
	ctx context.Context,
) error {
	err := errors.Join(reap.KillGroup(p.PID()), p.reapTagged(ctx))
	<-p.exited
	return err
}

func (p *Process) reapTagged(
	ctx context.Context,
) error {
	members, err := reap.Tagged(ctx, p.tag)
	if err != nil {
		return fmt.Errorf("reap tagged: %w", err)
	}
	return errors.Join(reap.KillTagged(ctx, p.tag), await.Exit(p.spec.Timeouts.Stop, members))
}

func (p *Process) Run(
	started chan<- error,
) {
	runtime.LockOSThread()
	err := p.cmd.Start()
	started <- err
	if err != nil {
		return
	}
	p.reap()
}

func (p *Process) reap() {
	p.waitErr = errors.Join(p.cmd.Wait(), p.log.Close())
	close(p.exited)
}

func saidBy(
	path string,
) error {
	log, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return fmt.Errorf("read the engine log: %w", err)
	}
	return fmt.Errorf("the engine said:\n%s", log[max(0, len(log)-logTail):])
}
