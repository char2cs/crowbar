package process

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Process struct {
	runner  *Runner
	spec    Spec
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
	runner *Runner,
	spec Spec,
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
	chunk OutputChunk,
	err error,
) {
	select {
	case <-p.stopped:
		return OutputChunk{}, p.cause
	default:
	}
	select {
	case next, open := <-p.out.chunks:
		if open {
			return next, nil
		}
		return OutputChunk{}, p.finished()
	case <-p.stopped:
		return OutputChunk{}, p.cause
	case <-ctx.Done():
		return OutputChunk{}, fmt.Errorf("process: read: %w", ctx.Err())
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
