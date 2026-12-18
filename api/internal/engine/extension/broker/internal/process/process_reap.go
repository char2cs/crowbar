package process

import (
	"context"
	"errors"
	"log/slog"
	"os/exec"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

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
	p.runner.slots.release(p.spec.Owner)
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
		return ceiling.ErrTimeout
	}
	return fault.ErrCancelled
}

func (r *Runner) record(
	proc *Process,
) {
	spec := proc.spec
	r.log.Info("process.run",
		slog.String("program", spec.Program),
		slog.String("template", spec.Template),
		slog.Int("args", len(spec.Args)),
		slog.Any("arguments", r.redactor.redact(spec.Args)),
		slog.String("cwd", spec.Dir),
		slog.Int("exit", proc.code),
		slog.Duration("duration", time.Since(proc.started)),
		slog.String("trace", spec.TraceID.String()),
	)
}

func (r *Runner) forget(
	proc *Process,
) {
	err := r.records.remove(proc.cmd.Process.Pid)
	if err != nil {
		r.log.Warn("process: record", slog.Any("err", err))
	}
}
