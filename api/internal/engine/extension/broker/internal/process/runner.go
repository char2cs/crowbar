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

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/clock"
	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const nulByte = "\x00"

type Runner struct {
	programs processPrograms
	env      []string
	limits   brokermodel.Limits
	clock    clock.Clock
	log      *slog.Logger
	slots    *processSlots
	redactor processRedactor
	records  *recordStore
	liveMu   sync.Mutex
	live     map[*Process]struct{}
}

func New(
	programs processPrograms,
	env []string,
	limits brokermodel.Limits,
	clock clock.Clock,
	runDir string,
	log *slog.Logger,
) (
	runner *Runner,
	err error,
) {
	redactor, err := newRedactor()
	if err != nil {
		return nil, err
	}
	records, err := newRecordStore(runDir)
	if err != nil {
		return nil, err
	}
	return &Runner{
		programs: programs,
		env:      env,
		limits:   limits,
		clock:    clock,
		log:      log,
		slots:    newSlots(limits.PerOwner, limits.Total),
		redactor: redactor,
		records:  records,
		live:     make(map[*Process]struct{}),
	}, nil
}

func (r *Runner) Run(
	ctx context.Context,
	spec brokermodel.Spec,
) (
	proc *Process,
	err error,
) {
	timeout, dir, err := r.prepare(spec)
	if err != nil {
		return nil, err
	}
	err = r.slots.acquire(ctx, spec.Owner, laneOf(spec.Origin))
	if err != nil {
		return nil, err
	}
	proc, err = r.launch(ctx, spec, dir, timeout)
	if err != nil {
		r.slots.release(spec.Owner)
		return nil, err
	}
	return proc, nil
}

func (r *Runner) prepare(
	spec brokermodel.Spec,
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
	spec brokermodel.Spec,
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

func DefaultLimits() (limits brokermodel.Limits) {
	return brokermodel.Limits{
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
	l brokermodel.Limits,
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

type processPrograms interface {
	Program(name string) (path string)
	Recover(name string) (changed bool)
}

type processSlots struct {
	mu       sync.Mutex
	perOwner int
	total    int
	running  map[domain.ExtensionID]int
	inUse    int
	queue    []*processWaiter
}

func newSlots(
	perOwner int,
	total int,
) (
	pool *processSlots,
) {
	return &processSlots{
		perOwner: perOwner,
		total:    total,
		running:  make(map[domain.ExtensionID]int),
	}
}

func laneOf(
	origin domain.Origin,
) (
	lane processLane,
) {
	if origin.Kind() == domain.OriginKindUser || origin.Kind() == domain.OriginKindAgent {
		return laneForeground
	}
	return laneBackground
}

func (s *processSlots) acquire(
	ctx context.Context,
	owner domain.ExtensionID,
	lane processLane,
) (
	err error,
) {
	entry := &processWaiter{owner: owner, lane: lane, granted: make(chan struct{})}
	s.mu.Lock()
	s.queue = append(s.queue, entry)
	s.dispatch()
	s.mu.Unlock()
	select {
	case <-entry.granted:
		return nil
	case <-ctx.Done():
		return s.abandon(entry, ctx.Err())
	}
}

func (s *processSlots) abandon(
	entry *processWaiter,
	cause error,
) (
	err error,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry.admitted {
		s.free(entry.owner)
	}
	s.queue = slices.DeleteFunc(s.queue, func(queued *processWaiter) bool { return queued == entry })
	return fmt.Errorf("process: wait for a slot: %w: %w", model.ErrCancelled, cause)
}

func (s *processSlots) release(
	owner domain.ExtensionID,
) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.free(owner)
}

func (s *processSlots) free(
	owner domain.ExtensionID,
) {
	s.running[owner]--
	s.inUse--
	s.dispatch()
}

func (s *processSlots) dispatch() {
	for _, lane := range []processLane{laneForeground, laneBackground} {
		if s.admitFirst(lane) {
			s.dispatch()
			return
		}
	}
}

func (s *processSlots) admitFirst(
	lane processLane,
) (
	admitted bool,
) {
	if s.inUse >= s.total {
		return false
	}
	index := slices.IndexFunc(s.queue, func(entry *processWaiter) bool {
		return entry.lane == lane && s.running[entry.owner] < s.perOwner
	})
	if index < 0 {
		return false
	}
	entry := s.queue[index]
	s.queue = slices.Delete(s.queue, index, index+1)
	s.running[entry.owner]++
	s.inUse++
	entry.admitted = true
	close(entry.granted)
	return true
}

type processLane int

const (
	laneBackground processLane = iota
	laneForeground
)

func covers(
	scope brokermodel.StopScope,
	spec brokermodel.Spec,
) (
	covered bool,
) {
	ownerMatches := scope.Owner == "" || scope.Owner == spec.Owner
	templateMatches := scope.Template == "" || scope.Template == spec.Template
	return ownerMatches && templateMatches
}
