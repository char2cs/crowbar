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
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/stream"
)

type child struct {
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

func newChild(
	runner *launcher,
	spec launch.Spec,
	cmd *exec.Cmd,
	out *output,
	cancel context.CancelCauseFunc,
) (
	proc *child,
) {
	return &child{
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

func (p *child) Read(
	ctx context.Context,
) (
	chunk stream.Chunk,
	err error,
) {
	for {
		if err = p.interrupted(); err != nil {
			return stream.Chunk{}, err
		}
		over := p.out.over()
		if next, found := p.out.take(); found {
			return next, nil
		}
		if over {
			return stream.Chunk{}, p.finished()
		}
		if err = p.await(ctx); err != nil {
			return stream.Chunk{}, err
		}
	}
}

func (p *child) await(
	ctx context.Context,
) error {
	select {
	case <-p.out.news:
	case <-p.out.ended:
	case <-p.stopped:
	case <-ctx.Done():
		return fmt.Errorf("process: read: %w", ctx.Err())
	}
	return nil
}

func (p *child) Wait(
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

func (p *child) Drop() {
	p.cancel(fault.ErrCancelled)
	p.out.close()
	<-p.exited
}

func (p *child) finished() error {
	if err := p.interrupted(); err != nil {
		return err
	}
	return io.EOF
}

func (p *child) interrupted() error {
	select {
	case <-p.stopped:
		return p.cause
	default:
		return nil
	}
}

func (p *child) reap() {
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
	notifyExit(p.spec)
	p.runner.record(p)
}

func notifyExit(
	spec launch.Spec,
) {
	if spec.OnExit == nil {
		return
	}
	spec.OnExit()
}

func (p *child) watch(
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
		return fault.ErrTimeout
	}
	return fault.ErrCancelled
}
