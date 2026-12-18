package process

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"time"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

type Process struct {
	runner  *Runner
	spec    brokermodel.Spec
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
	spec brokermodel.Spec,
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
	chunk brokermodel.OutputChunk,
	err error,
) {
	select {
	case <-p.stopped:
		return brokermodel.OutputChunk{}, p.cause
	default:
	}
	select {
	case next, open := <-p.out.chunks:
		if open {
			return next, nil
		}
		return brokermodel.OutputChunk{}, p.finished()
	case <-p.stopped:
		return brokermodel.OutputChunk{}, p.cause
	case <-ctx.Done():
		return brokermodel.OutputChunk{}, fmt.Errorf("process: read: %w", ctx.Err())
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
	p.cancel(fault.ErrCancelled)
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
