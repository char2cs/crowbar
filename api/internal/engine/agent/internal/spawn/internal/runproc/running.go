package runproc

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	osexec "os/exec"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/binpath"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/procenv"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawnarg"
)

const waitDelay = 500 * time.Millisecond

var ErrCommandUnavailable = errors.New("agents: provider command is unavailable")

type running struct {
	options spawnarg.RunnerOptions
	stdout  *outputBudget
	stderr  *outputBudget
}

func NewRunner(
	options spawnarg.RunnerOptions,
) Runner {
	return &running{
		options: options,
		stdout:  newOutputBudget(options.MaxStdout),
		stderr:  newOutputBudget(options.MaxStderr),
	}
}

func (r *running) Run(
	ctx context.Context,
	argv []string,
) (
	[]byte,
	error,
) {
	release, err := r.acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	return r.execute(ctx, argv)
}

func (r *running) acquire(
	ctx context.Context,
) (
	release func(),
	err error,
) {
	if r.options.Acquire == nil {
		return func() {}, nil
	}
	return r.options.Acquire(ctx)
}

func (r *running) execute(
	ctx context.Context,
	argv []string,
) (
	[]byte,
	error,
) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	commandCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	stdout := newBoundedBuffer(r.stdout, cancel)
	stderr := newBoundedBuffer(r.stderr, cancel)
	runErr := r.runUntilDone(commandCtx, argv, stdout, stderr)

	if stdout.Exceeded() || stderr.Exceeded() {
		return nil, ErrOutputLimit
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if runErr != nil {
		return nil, classifyRunError(runErr)
	}
	return stdout.Bytes(), nil
}

func (r *running) runUntilDone(
	commandCtx context.Context,
	argv []string,
	stdout io.Writer,
	stderr io.Writer,
) error {
	executable := procenv.ResolveExecutable(r.options.Executable, r.options.Env, binpath.Resolve)
	cmd := &osexec.Cmd{
		Path:      executable,
		Args:      append([]string{executable}, argv...),
		Dir:       r.options.Cwd,
		Env:       append([]string(nil), r.options.Env...),
		Stdout:    stdout,
		Stderr:    stderr,
		WaitDelay: waitDelay,
	}
	procenv.IsolateProcessGroup(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	stopWatching := context.AfterFunc(commandCtx, func() { killAndReport(cmd.Process) })
	defer stopWatching()
	return cmd.Wait()
}

func killAndReport(
	proc *os.Process,
) {
	if err := procenv.KillProcessTree(proc); err != nil && !errors.Is(err, os.ErrProcessDone) {
		slog.Warn("agents: provider command: kill after cancellation", "err", err)
	}
}

func classifyRunError(
	err error,
) error {
	if errors.Is(err, osexec.ErrNotFound) || errors.Is(err, os.ErrNotExist) {
		return ErrCommandUnavailable
	}
	var exitErr *osexec.ExitError
	if errors.As(err, &exitErr) {
		return &ExitError{Code: exitErr.ExitCode()}
	}
	return ErrCommandFailed
}
