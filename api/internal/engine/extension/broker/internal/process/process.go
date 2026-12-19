package process

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/stream"
)

type Process struct {
	runner  *launcher
	spec    launch.Spec
	cmd     *exec.Cmd
	out     *output
	started time.Time
	cancel  context.CancelCauseFunc
	exited  chan struct{}
	stopped chan struct{}
	code    int
	cause   error
}

func newProcess(
	runner *launcher,
	spec launch.Spec,
	cmd *exec.Cmd,
	out *output,
	cancel context.CancelCauseFunc,
) (
	proc *Process,
) {
	return &Process{
		runner:  runner,
		spec:    spec,
		cmd:     cmd,
		out:     out,
		started: time.Now(),
		cancel:  cancel,
		exited:  make(chan struct{}),
		stopped: make(chan struct{}),
	}
}

func (p *Process) Read(
	ctx context.Context,
) (
	chunk stream.Chunk,
	err error,
) {
	select {
	case <-p.stopped:
		return stream.Chunk{}, p.cause
	default:
	}
	select {
	case next, open := <-p.out.chunks:
		if open {
			return next, nil
		}
		return stream.Chunk{}, p.finished()
	case <-p.stopped:
		return stream.Chunk{}, p.cause
	case <-ctx.Done():
		return stream.Chunk{}, fmt.Errorf("process: read: %w", ctx.Err())
	}
}

func (p *Process) Wait(
	ctx context.Context,
) (
	code int,
	err error,
) {
	select {
	case <-p.exited:
	case <-p.stopped:
	case <-ctx.Done():
		return 0, fmt.Errorf("process: wait: %w", ctx.Err())
	}
	select {
	case <-p.stopped:
		return 0, p.cause
	default:
		return p.code, nil
	}
}

func (p *Process) Drop() {
	p.cancel(model.ErrCancelled)
	p.out.close()
	<-p.exited
}

func (p *Process) finished() (err error) {
	select {
	case <-p.stopped:
		return p.cause
	default:
		return io.EOF
	}
}

func (p *Process) reap() {
	err := p.cmd.Wait()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		p.runner.log.Warn("process: wait", slog.Any("err", err))
	}
	p.code = p.cmd.ProcessState.ExitCode()
	close(p.exited)
	p.cancel(nil)
	p.runner.forget(p)
	p.runner.untrack(p)
	p.runner.slots.Release(p.spec.Owner)
	p.runner.record(p)
}

func (p *Process) watch(
	runCtx context.Context,
) {
	select {
	case <-p.exited:
		return
	case <-runCtx.Done():
	}
	select {
	case <-p.exited:
		return
	default:
	}
	p.cause = interruption(context.Cause(runCtx))
	close(p.stopped)
	p.out.close()
	p.runner.terminate(p.cmd.Process.Pid, p.exited)
}

func interruption(
	cause error,
) (
	err error,
) {
	if errors.Is(cause, context.DeadlineExceeded) {
		return model.ErrTimeout
	}
	return model.ErrCancelled
}
