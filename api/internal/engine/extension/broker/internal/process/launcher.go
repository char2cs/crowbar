package process

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/launch"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/redact"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const nulByte = "\x00"

type launcher struct {
	programs resolver
	env      []string
	limits   launch.Limits
	clock    clock.Clock
	log      *slog.Logger
	slots    *slot.Table
	redactor redact.Redactor
	records  *orphan.Store
	liveMu   sync.Mutex
	live     map[*Process]struct{}
}

func New(
	programs resolver,
	env []string,
	limits launch.Limits,
	clock clock.Clock,
	runDir string,
	log *slog.Logger,
) (
	runner Runner,
	err error,
) {
	masker, err := redact.New()
	if err != nil {
		return nil, err
	}
	records, err := orphan.NewStore(runDir)
	if err != nil {
		return nil, err
	}
	return &launcher{
		programs: programs,
		env:      env,
		limits:   limits,
		clock:    clock,
		log:      log,
		slots:    slot.NewTable(limits.PerOwner, limits.Total),
		redactor: masker,
		records:  records,
		live:     make(map[*Process]struct{}),
	}, nil
}

func (r *launcher) Run(
	ctx context.Context,
	spec launch.Spec,
) (
	proc *Process,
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
		return 0, "", model.Invalid{Reason: "program and arguments cannot contain NUL"}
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
		PerOwner:       model.ProcessesPerExtension,
		Total:          model.ProcessesTotal,
		ChildBuffer:    model.ProcessChildBuffer,
		CallOutput:     model.ProcessCallOutput,
		DefaultTimeout: model.DefaultProcessTimeout,
		MaxTimeout:     model.MaxProcessTimeout,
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
		return 0, model.Invalid{Reason: "timeout out of range"}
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
		return "", fmt.Errorf("process: working directory %q: %w", dir, model.ErrWorkdirNotAbsolute)
	}
	resolved, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return "", fmt.Errorf("process: resolve working directory %q: %w", dir, err)
	}
	if !slices.ContainsFunc(roots, func(root string) bool { return contains(root, resolved) }) {
		return "", fmt.Errorf("process: working directory %q: %w", dir, model.ErrWorkdirOutsideRoots)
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
	proc *Process,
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
	proc *Process,
) {
	err := r.records.Remove(proc.cmd.Process.Pid)
	if err != nil {
		r.log.Warn("process: record", slog.Any("err", err))
	}
}
