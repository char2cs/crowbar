package process

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (r *Runner) launch(
	ctx context.Context,
	spec brokermodel.Spec,
	dir string,
	timeout time.Duration,
) (
	proc *Process,
	err error,
) {
	out, err := newOutput(r.log, r.limits.ChildBuffer, r.limits.CallOutput)
	if err != nil {
		return nil, err
	}
	cmd, err := r.start(spec, dir, out)
	if err != nil {
		out.discard()
		return nil, err
	}
	err = r.records.add(cmd.Process.Pid)
	if err != nil {
		r.abort(cmd)
		out.discard()
		return nil, err
	}
	out.handOver()
	base, cancel := context.WithCancelCause(ctx)
	runCtx, cancelTimeout := context.WithTimeoutCause(base, timeout, context.DeadlineExceeded)
	proc = newProcess(r, spec, cmd, out, func(cause error) {
		cancel(cause)
		cancelTimeout()
	})
	out.run()
	r.track(proc)
	go proc.reap()
	go proc.watch(runCtx)
	return proc, nil
}

func (r *Runner) start(
	spec brokermodel.Spec,
	dir string,
	out *output,
) (
	cmd *exec.Cmd,
	err error,
) {
	cmd, err = r.begin(r.programs.Program(spec.Program), spec, dir, out)
	if notFound(err) && r.programs.Recover(spec.Program) {
		cmd, err = r.begin(r.programs.Program(spec.Program), spec, dir, out)
	}
	if notFound(err) {
		return nil, fmt.Errorf("process: start %q: %w", spec.Program, model.ErrProgramNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("process: start %q: %w", spec.Program, err)
	}
	return cmd, nil
}

func (r *Runner) begin(
	path string,
	spec brokermodel.Spec,
	dir string,
	out *output,
) (
	cmd *exec.Cmd,
	err error,
) {
	if !filepath.IsAbs(path) {
		return nil, fs.ErrNotExist
	}
	cmd = &exec.Cmd{
		Path:        path,
		Args:        append([]string{path}, spec.Args...),
		Dir:         dir,
		Env:         environment(r.env, spec.Env, filepath.Dir(path)),
		Stdout:      out.writers[brokermodel.Stdout],
		Stderr:      out.writers[brokermodel.Stderr],
		SysProcAttr: &syscall.SysProcAttr{Setsid: true},
	}
	if len(spec.Stdin) > 0 {
		cmd.Stdin = bytes.NewReader(spec.Stdin)
	}
	return cmd, cmd.Start()
}

func notFound(
	err error,
) (
	missing bool,
) {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, exec.ErrNotFound)
}

func (r *Runner) abort(
	cmd *exec.Cmd,
) {
	r.signal(cmd.Process.Pid, syscall.SIGKILL)
	err := cmd.Wait()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		r.log.Warn("process: wait", slog.Any("err", err))
	}
}

func (r *Runner) terminate(
	group int,
	exited <-chan struct{},
) {
	r.signal(group, syscall.SIGTERM)
	grace := r.clock.After(r.limits.Grace)
	select {
	case <-exited:
	case <-grace:
		r.signal(group, syscall.SIGKILL)
	}
}

func (r *Runner) signal(
	group int,
	signal syscall.Signal,
) {
	err := syscall.Kill(-group, signal)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		r.log.Warn("process: signal group", slog.Int("group", group), slog.String("signal", signal.String()), slog.Any("err", err))
	}
}

type processWaiter struct {
	owner    domain.ExtensionID
	lane     processLane
	granted  chan struct{}
	admitted bool
}

func (r *Runner) Drain(
	ctx context.Context,
	scope brokermodel.StopScope,
) {
	procs := r.covered(scope)
	finished := make(chan struct{})
	go func() {
		for _, proc := range procs {
			<-proc.exited
		}
		close(finished)
	}()
	expired := r.clock.After(r.limits.DrainWait)
	select {
	case <-finished:
		return
	case <-expired:
	case <-ctx.Done():
	}
	for _, proc := range procs {
		proc.cancel(model.ErrCancelled)
	}
	<-finished
}

func (r *Runner) track(
	proc *Process,
) {
	r.liveMu.Lock()
	defer r.liveMu.Unlock()
	r.live[proc] = struct{}{}
}

func (r *Runner) untrack(
	proc *Process,
) {
	r.liveMu.Lock()
	defer r.liveMu.Unlock()
	delete(r.live, proc)
}

func (r *Runner) covered(
	scope brokermodel.StopScope,
) (
	procs []*Process,
) {
	r.liveMu.Lock()
	defer r.liveMu.Unlock()
	procs = slices.Collect(maps.Keys(r.live))
	return slices.DeleteFunc(procs, func(proc *Process) bool { return !covers(scope, proc.spec) })
}
