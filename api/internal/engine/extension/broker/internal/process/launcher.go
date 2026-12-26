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
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/redact"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/argument"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/stream"
)

const nulByte = "\x00"

type launcher struct {
	programs resolver
	env      []string
	limits   launch.Limits
	clock    clock.Clock
	log      *slog.Logger
	slots    slot.Table
	redactor redact.Masker
	records  orphan.Store
	liveMu   sync.Mutex
	live     map[*child]struct{}
}

func (r *launcher) Run(
	ctx context.Context,
	spec launch.Spec,
) (
	proc Process,
	err error,
) {
	proc, err = r.admit(ctx, spec)
	if err != nil {
		notifyExit(spec)
		return nil, err
	}
	return proc, nil
}

func (r *launcher) admit(
	ctx context.Context,
	spec launch.Spec,
) (
	proc Process,
	err error,
) {
	timeout, dir, err := r.prepare(spec)
	if err != nil {
		return nil, err
	}
	err = r.slots.Acquire(ctx, spec.Owner, slot.LaneOf(spec.Origin))
	if err != nil {
		return nil, err
	}
	proc, err = r.launch(ctx, spec, dir, timeout)
	if err != nil {
		r.slots.Release(spec.Owner)
		return nil, err
	}
	return proc, nil
}

func (r *launcher) prepare(
	spec launch.Spec,
) (
	timeout time.Duration,
	dir string,
	err error,
) {
	if hasNul(spec) {
		return 0, "", fault.Invalid{Reason: "program and arguments cannot contain NUL"}
	}
	timeout, err = clampTimeout(r.limits, spec.Timeout)
	if err != nil {
		return 0, "", err
	}
	dir, err = workdir(spec.Dir, spec.Roots)
	if err != nil {
		return 0, "", err
	}
	return timeout, dir, nil
}

func hasNul(
	spec launch.Spec,
) (
	found bool,
) {
	hasNulByte := func(text string) bool { return strings.Contains(text, nulByte) }
	return hasNulByte(spec.Program) ||
		hasNulByte(spec.Dir) ||
		slices.ContainsFunc(spec.Args, hasNulByte) ||
		slices.ContainsFunc(spec.Env, hasNulByte)
}

const (
	stopGrace = 5 * time.Second
	drainWait = 10 * time.Second
)

func DefaultLimits() (limits launch.Limits) {
	return launch.Limits{
		PerOwner:       quota.ProcessesPerExtension,
		Total:          quota.ProcessesTotal,
		ChildBuffer:    quota.ProcessChildBuffer,
		CallOutput:     quota.ProcessCallOutput,
		DefaultTimeout: quota.DefaultProcessTimeout,
		MaxTimeout:     quota.MaxProcessTimeout,
		Grace:          stopGrace,
		DrainWait:      drainWait,
	}
}

func clampTimeout(
	l launch.Limits,
	requested time.Duration,
) (
	limit time.Duration,
	err error,
) {
	if requested < 0 {
		return 0, fault.Invalid{Reason: "timeout out of range"}
	}
	if requested == 0 {
		return l.DefaultTimeout, nil
	}
	return min(requested, l.MaxTimeout), nil
}

func workdir(
	dir string,
	roots []string,
) (
	resolved string,
	err error,
) {
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("process: working directory %q: %w", dir, argument.ErrWorkdirNotAbsolute)
	}
	resolved, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return "", fmt.Errorf("process: resolve working directory %q: %w", dir, err)
	}
	if !slices.ContainsFunc(roots, func(root string) bool { return contains(root, resolved) }) {
		return "", fmt.Errorf("process: working directory %q: %w", dir, argument.ErrWorkdirOutsideRoots)
	}
	return resolved, nil
}

func contains(
	root string,
	dir string,
) (
	inside bool,
) {
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(canonical, dir)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

const (
	pathName      = "PATH"
	crowbarPrefix = "CROWBAR_"
	pairSeparator = "="
	pathListSep   = string(filepath.ListSeparator)
)

func environment(
	base []string,
	passed []string,
	programDir string,
) (
	env []string,
) {
	inherited := ""
	for _, entry := range base {
		name, value, _ := strings.Cut(entry, pairSeparator)
		if name == pathName {
			inherited = value
			continue
		}
		if !strings.HasPrefix(name, crowbarPrefix) && !overridden(name, passed) {
			env = append(env, entry)
		}
	}
	env = append(env, passed...)
	return append(env, pathName+pairSeparator+searchPath(inherited, programDir))
}

func overridden(
	name string,
	passed []string,
) (
	found bool,
) {
	return slices.ContainsFunc(passed, func(entry string) bool {
		passedName, _, _ := strings.Cut(entry, pairSeparator)
		return passedName == name
	})
}

func searchPath(
	inherited string,
	programDir string,
) (
	path string,
) {
	dirs := filepath.SplitList(inherited)
	if programDir == "" || slices.Contains(dirs, programDir) {
		return inherited
	}
	return strings.Join(append([]string{programDir}, dirs...), pathListSep)
}

func covers(
	scope launch.StopScope,
	spec launch.Spec,
) (
	covered bool,
) {
	ownerMatches := scope.Owner == "" || scope.Owner == spec.Owner
	templateMatches := scope.Template == "" || scope.Template == spec.Template
	return ownerMatches && templateMatches
}

func (r *launcher) record(
	proc *child,
) {
	spec := proc.spec
	r.log.Info("process.run",
		slog.String("program", spec.Program),
		slog.String("template", spec.Template),
		slog.Int("args", len(spec.Args)),
		slog.Any("arguments", r.redactor.Redact(spec.Args)),
		slog.String("cwd", spec.Dir),
		slog.Int("exit", proc.code),
		slog.Duration("duration", time.Since(proc.started)),
		slog.String("trace", spec.TraceID.String()),
	)
}

func (r *launcher) forget(
	proc *child,
) {
	err := r.records.Remove(proc.cmd.Process.Pid)
	if err != nil {
		r.log.Warn("process: record", slog.Any("err", err))
	}
}

func (r *launcher) launch(
	ctx context.Context,
	spec launch.Spec,
	dir string,
	timeout time.Duration,
) (
	proc *child,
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
	err = r.records.Add(cmd.Process.Pid)
	if err != nil {
		r.abort(cmd)
		out.discard()
		return nil, err
	}
	out.handOver()
	base, cancel := context.WithCancelCause(ctx)
	runCtx, cancelTimeout := context.WithTimeoutCause(base, timeout, context.DeadlineExceeded)
	proc = newChild(r, spec, cmd, out, func(cause error) {
		cancel(cause)
		cancelTimeout()
	})
	out.run()
	r.track(proc)
	go proc.reap()
	go proc.watch(runCtx)
	return proc, nil
}

func (r *launcher) start(
	spec launch.Spec,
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
		return nil, fmt.Errorf("process: start %q: %w", spec.Program, argument.ErrProgramNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("process: start %q: %w", spec.Program, err)
	}
	return cmd, nil
}

func (r *launcher) begin(
	path string,
	spec launch.Spec,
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
		Stdout:      out.writers[stream.Stdout],
		Stderr:      out.writers[stream.Stderr],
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

func (r *launcher) abort(
	cmd *exec.Cmd,
) {
	r.signal(cmd.Process.Pid, syscall.SIGKILL)
	err := cmd.Wait()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		r.log.Warn("process: wait", slog.Any("err", err))
	}
}

func (r *launcher) terminate(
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

func (r *launcher) signal(
	group int,
	signal syscall.Signal,
) {
	err := syscall.Kill(-group, signal)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		r.log.Warn("process: signal group", slog.Int("group", group), slog.String("signal", signal.String()), slog.Any("err", err))
	}
}

func (r *launcher) Drain(
	ctx context.Context,
	scope launch.StopScope,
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
		proc.cancel(fault.ErrCancelled)
	}
	<-finished
}

func (r *launcher) track(
	proc *child,
) {
	r.liveMu.Lock()
	defer r.liveMu.Unlock()
	r.live[proc] = struct{}{}
}

func (r *launcher) untrack(
	proc *child,
) {
	r.liveMu.Lock()
	defer r.liveMu.Unlock()
	delete(r.live, proc)
}

func (r *launcher) covered(
	scope launch.StopScope,
) (
	procs []*child,
) {
	r.liveMu.Lock()
	defer r.liveMu.Unlock()
	procs = slices.Collect(maps.Keys(r.live))
	return slices.DeleteFunc(procs, func(proc *child) bool { return !covers(scope, proc.spec) })
}
