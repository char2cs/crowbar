package registry_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/registry"
)

var errStartFailed = errors.New("start failed")

type journal struct {
	mu      sync.Mutex
	entries []string
}

func (j *journal) add(
	entry string,
) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.entries = append(j.entries, entry)
}

func (j *journal) all() []string {
	j.mu.Lock()
	defer j.mu.Unlock()
	return append([]string(nil), j.entries...)
}

type fakeProc struct {
	name     string
	journal  *journal
	startErr error
	gate     chan struct{}
	started  chan struct{}
	stopped  chan struct{}
	stopOnce sync.Once
	drain    <-chan struct{}

	cancelled chan struct{}
	returned  chan struct{}
}

func newFakeProc(
	name string,
	j *journal,
	startErr error,
) *fakeProc {
	return &fakeProc{
		name:     name,
		journal:  j,
		startErr: startErr,
		started:  make(chan struct{}),
		stopped:  make(chan struct{}),

		cancelled: make(chan struct{}),
		returned:  make(chan struct{}),
	}
}

func (p *fakeProc) Start(
	ctx context.Context,
) error {
	p.journal.add("start:" + p.name)
	defer close(p.returned)
	context.AfterFunc(ctx, func() { close(p.cancelled) })
	close(p.started)
	if p.gate == nil {
		return p.startErr
	}
	select {
	case <-p.gate:
		return p.startErr
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *fakeProc) Retire() {
	p.journal.add("retire:" + p.name)
	if p.drain != nil {
		<-p.drain
	}
}

func (p *fakeProc) Stop() {
	p.stopOnce.Do(func() {
		p.journal.add("stop:" + p.name)
		close(p.stopped)
	})
}

type fakeTimer struct {
	d       time.Duration
	fn      func()
	mu      sync.Mutex
	stopped bool
}

func (t *fakeTimer) Stop() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	was := !t.stopped
	t.stopped = true
	return was
}

func (t *fakeTimer) fire() {
	t.fn()
}

type registryRig struct {
	registry *registry.Registry
	journal  *journal
	procs    chan *fakeProc
	specs    chan registry.Spec
	timers   chan *fakeTimer
	failures map[string]error
	gates    map[string]chan struct{}
	built    atomic.Int32
}

func newRegistryRig(
	t *testing.T,
) (
	rig *registryRig,
) {
	t.Helper()
	rig = &registryRig{
		journal:  &journal{},
		procs:    make(chan *fakeProc, 16),
		specs:    make(chan registry.Spec, 16),
		timers:   make(chan *fakeTimer, 16),
		failures: map[string]error{},
		gates:    map[string]chan struct{}{},
	}
	build := func(
		spec registry.Spec,
	) (
		registry.Proc,
		error,
	) {
		rig.specs <- spec
		p := newFakeProc(fmt.Sprintf("%s#%d", spec.Key, rig.built.Add(1)), rig.journal, rig.failures[spec.Key])
		p.gate = rig.gates[spec.Key]
		rig.procs <- p
		return p, nil
	}
	newTimer := func(
		d time.Duration,
		fn func(),
	) (
		timer registry.Timer,
	) {
		ft := &fakeTimer{d: d, fn: fn}
		rig.timers <- ft
		return ft
	}
	rig.registry = registry.NewRegistry(t.Context(), build, newTimer)
	t.Cleanup(rig.registry.Close)
	return rig
}

func (r *registryRig) nextProc() *fakeProc {
	return <-r.procs
}

func TestRegistry_Watch(t *testing.T) {
	tests := []struct {
		name  string
		watch func(r *registry.Registry) error
		want  registry.Spec
	}{
		{
			name:  "patterns only",
			watch: func(r *registry.Registry) error { return r.Watch("/p", "k", nil, []string{"a"}) },
			want:  registry.Spec{Key: "k", Root: "/p", IgnorePatterns: []string{"a"}},
		},
		{
			name:  "globs and patterns",
			watch: func(r *registry.Registry) error { return r.Watch("/p", "k", []string{"*.log"}, []string{"a"}) },
			want:  registry.Spec{Key: "k", Root: "/p", IgnoreGlobs: []string{"*.log"}, IgnorePatterns: []string{"a"}},
		},
		{
			name:  "a folder watch reports staleness",
			watch: func(r *registry.Registry) error { return r.WatchFolder("/p", "k", []string{"*.log"}, []string{"a"}) },
			want:  registry.Spec{Key: "k", Root: "/p", IgnoreGlobs: []string{"*.log"}, IgnorePatterns: []string{"a"}, Report: model.ReportStale},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newRegistryRig(t)

			require.NoError(t, tt.watch(rig.registry))

			assert.Equal(t, tt.want, <-rig.specs)
			<-rig.nextProc().started
		})
	}
}

func TestRegistry_WatchBuildError(t *testing.T) {
	errBuild := errors.New("bad globs")
	r := registry.NewRegistry(
		t.Context(),
		func(
			registry.Spec,
		) (
			registry.Proc,
			error,
		) {
			return nil, errBuild
		},
		registry.SystemTimer,
	)
	t.Cleanup(r.Close)

	err := r.Watch("/p", "k", nil, nil)

	assert.ErrorIs(t, err, errBuild)
}

func TestRegistry_WatchSameSpecKeepsRunningWatcher(t *testing.T) {
	rig := newRegistryRig(t)
	require.NoError(t, rig.registry.Watch("/p", "k", nil, []string{"a"}))
	first := rig.nextProc()
	<-first.started

	require.NoError(t, rig.registry.Watch("/p", "k", nil, []string{"a"}))
	second := rig.nextProc()
	rig.registry.Close()

	assert.Equal(t, []string{"start:k#1", "stop:k#1"}, rig.journal.all())
	select {
	case <-second.started:
		t.Fatal("second watcher started")
	default:
	}
}

func TestRegistry_ReissueReplacesAfterNewStarted(t *testing.T) {
	tests := []struct {
		name  string
		first func(r *registry.Registry) error
		again func(r *registry.Registry) error
	}{
		{
			name:  "patterns change",
			first: func(r *registry.Registry) error { return r.Watch("/p", "k", nil, []string{"a"}) },
			again: func(r *registry.Registry) error { return r.Watch("/p", "k", nil, []string{"b"}) },
		},
		{
			name:  "globs change",
			first: func(r *registry.Registry) error { return r.Watch("/p", "k", []string{"a"}, nil) },
			again: func(r *registry.Registry) error { return r.Watch("/p", "k", []string{"b"}, nil) },
		},
		{
			name:  "root changes",
			first: func(r *registry.Registry) error { return r.Watch("/p", "k", nil, nil) },
			again: func(r *registry.Registry) error { return r.Watch("/q", "k", nil, nil) },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newRegistryRig(t)
			require.NoError(t, tt.first(rig.registry))
			first := rig.nextProc()
			<-first.started

			require.NoError(t, tt.again(rig.registry))
			second := rig.nextProc()
			<-first.stopped

			<-second.started
			assert.Equal(t, []string{"start:k#1", "start:k#2", "retire:k#1", "stop:k#1"}, rig.journal.all())
		})
	}
}

func TestRegistry_UnwatchLingers(t *testing.T) {
	rig := newRegistryRig(t)
	require.NoError(t, rig.registry.Watch("/p", "k", nil, nil))
	proc := rig.nextProc()
	<-proc.started

	rig.registry.Unwatch("k")
	timer := <-rig.timers

	assert.Equal(t, 10*time.Second, timer.d)
	select {
	case <-proc.stopped:
		t.Fatal("stopped before the linger expired")
	default:
	}
	timer.fire()
	<-proc.stopped
	assert.Equal(t, []string{"start:k#1", "stop:k#1"}, rig.journal.all(), "an expired watch drops what it holds")
}

func TestRegistry_WatchDuringLingerCancelsExpiry(t *testing.T) {
	rig := newRegistryRig(t)
	require.NoError(t, rig.registry.Watch("/p", "k", nil, nil))
	proc := rig.nextProc()
	<-proc.started
	rig.registry.Unwatch("k")
	timer := <-rig.timers

	require.NoError(t, rig.registry.Watch("/p", "k", nil, nil))
	timer.fire()
	rig.registry.Close()

	assert.True(t, timer.stopped)
	assert.Equal(t, []string{"start:k#1", "stop:k#1"}, rig.journal.all())
}

func TestRegistry_LingerResetByRepeatedUnwatch(t *testing.T) {
	rig := newRegistryRig(t)
	require.NoError(t, rig.registry.Watch("/p", "k", nil, nil))
	proc := rig.nextProc()
	<-proc.started
	rig.registry.Unwatch("k")
	stale := <-rig.timers

	rig.registry.Unwatch("k")
	current := <-rig.timers
	stale.fire()

	select {
	case <-proc.stopped:
		t.Fatal("stale timer stopped the watcher")
	default:
	}
	current.fire()
	<-proc.stopped
	assert.True(t, stale.stopped)
}

func TestRegistry_UnwatchUnknownKeyIsNoop(t *testing.T) {
	rig := newRegistryRig(t)

	rig.registry.Unwatch("missing")

	assert.Empty(t, rig.timers)
}

func TestRegistry_StartFailureRetiresKey(t *testing.T) {
	rig := newRegistryRig(t)
	rig.failures["k"] = errStartFailed
	require.ErrorIs(t, rig.registry.Watch("/p", "k", nil, nil), errStartFailed)
	failed := rig.nextProc()

	<-failed.stopped
	rig.registry.Unwatch("k")

	assert.Empty(t, rig.timers)
	delete(rig.failures, "k")
	require.NoError(t, rig.registry.Watch("/p", "k", nil, nil))
	retry := rig.nextProc()
	<-retry.started
	assert.NotSame(t, failed, retry)
}

func TestRegistry_CloseStopsEverything(t *testing.T) {
	rig := newRegistryRig(t)
	require.NoError(t, rig.registry.Watch("/a", "a", nil, nil))
	require.NoError(t, rig.registry.Watch("/b", "b", []string{"x"}, nil))
	first, second := rig.nextProc(), rig.nextProc()
	<-first.started
	<-second.started
	rig.registry.Unwatch("a")
	timer := <-rig.timers

	rig.registry.Close()

	<-first.stopped
	<-second.stopped
	assert.True(t, timer.stopped)
	require.ErrorIs(t, rig.registry.Watch("/c", "c", nil, nil), owner.ErrClosed)
	rig.registry.Unwatch("a")
	timer.fire()
}

func TestRegistry_ParentContextCancelStopsEverything(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	j := &journal{}
	procs := make(chan *fakeProc, 1)
	r := registry.NewRegistry(ctx, func(
		spec registry.Spec,
	) (
		registry.Proc,
		error,
	) {
		p := newFakeProc(spec.Key, j, nil)
		procs <- p
		return p, nil
	}, registry.SystemTimer)
	require.NoError(t, r.Watch("/p", "k", nil, nil))
	proc := <-procs
	<-proc.started

	cancel()
	r.Close()

	<-proc.stopped
}

func watching(
	r *registry.Registry,
	patterns []string,
) (
	result chan error,
) {
	result = make(chan error, 1)
	go func() { result <- r.Watch("/p", "k", nil, patterns) }()
	return result
}

func requireOutcome(
	t *testing.T,
	got error,
	want error,
	code problem.Code,
) {
	t.Helper()
	require.ErrorIs(t, got, want)
	if want == nil {
		return
	}
	require.Equal(t, code, problem.CodeOf(got))
}

func TestRegistry_WatchReportsTheOutcomeOfTheStart(t *testing.T) {
	tests := []struct {
		name  string
		start error
		code  problem.Code
	}{
		{name: "started"},
		{name: "refused", start: errStartFailed, code: problem.Internal},
		{name: "no watches left", start: fmt.Errorf("walk: %w", owner.ErrWatchLimit), code: problem.WatchLimit},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newRegistryRig(t)
			rig.failures["k"] = tt.start
			rig.gates["k"] = make(chan struct{})
			first := watching(rig.registry, nil)
			<-rig.nextProc().started
			second := watching(rig.registry, nil)
			rig.nextProc()
			require.Empty(t, first)

			close(rig.gates["k"])

			requireOutcome(t, <-first, tt.start, tt.code)
			requireOutcome(t, <-second, tt.start, tt.code)
		})
	}
}

func TestRegistry_AWaitingWatchGetsTheOutcomeOfTheSpecThatReplacedIt(t *testing.T) {
	rig := newRegistryRig(t)
	rig.gates["k"] = make(chan struct{})
	first := watching(rig.registry, []string{"a"})
	old := rig.nextProc()
	<-old.started
	rig.gates["k"] = make(chan struct{})
	second := watching(rig.registry, []string{"b"})
	<-rig.nextProc().started
	require.Empty(t, first)

	close(rig.gates["k"])

	require.NoError(t, <-first)
	require.NoError(t, <-second)
	<-old.stopped
}

func TestRegistry_CloseEndsAWaitingWatch(t *testing.T) {
	rig := newRegistryRig(t)
	rig.gates["k"] = make(chan struct{})
	waiting := watching(rig.registry, nil)
	proc := rig.nextProc()
	<-proc.started

	rig.registry.Close()

	require.ErrorIs(t, <-waiting, owner.ErrClosed)
	<-proc.stopped
}

func TestRegistry_AFolderWatchDoesNotWaitForItsStart(t *testing.T) {
	rig := newRegistryRig(t)
	rig.failures["k"] = errStartFailed
	rig.gates["k"] = make(chan struct{})

	require.NoError(t, rig.registry.WatchFolder("/p", "k", nil, nil))

	proc := rig.nextProc()
	<-proc.started
	close(rig.gates["k"])
	<-proc.stopped
}

type startedProc struct {
	registry.Proc

	started chan struct{}
}

func (p startedProc) Start(
	ctx context.Context,
) error {
	defer close(p.started)
	return p.Proc.Start(ctx)
}

func newTreeRegistry(
	t *testing.T,
) (
	r *registry.Registry,
	rec *registry.Recorder,
	started chan chan struct{},
) {
	t.Helper()
	rec = registry.NewRecorder()
	started = make(chan chan struct{}, 4)
	trees := registry.NewTreeProcs(rec, func(
		string,
		[]string,
	) registry.Matcher {
		return registry.NamedMatcher{}
	})
	r = registry.NewRegistry(t.Context(), func(
		spec registry.Spec,
	) (
		observed registry.Proc,
		err error,
	) {
		proc, err := trees(spec)
		if err != nil {
			return nil, err
		}
		ready := make(chan struct{})
		started <- ready
		return startedProc{Proc: proc, started: ready}, nil
	}, registry.SystemTimer)
	t.Cleanup(r.Close)
	return r, rec, started
}

type watchCall func(
	r *registry.Registry,
	root string,
	patterns []string,
) error

func appWatch(
	r *registry.Registry,
	root string,
	patterns []string,
) error {
	return r.Watch(root, "k", nil, patterns)
}

func folderWatch(
	r *registry.Registry,
	root string,
	patterns []string,
) error {
	return r.WatchFolder(root, "k", nil, patterns)
}

func TestRegistry_AReplacedTreeWatchReportsWhatItHeld(t *testing.T) {
	tests := []struct {
		name  string
		watch watchCall
	}{
		{name: "app watch", watch: appWatch},
		{name: "folder watch", watch: folderWatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			r, rec, started := newTreeRegistry(t)
			require.NoError(t, tt.watch(r, root, []string{"a"}))
			<-<-started

			require.NoError(t, os.WriteFile(filepath.Join(root, "first.txt"), []byte("x"), 0o600))
			require.NoError(t, tt.watch(r, root, []string{"b"}))

			assert.True(t, rec.Await(registry.PathIs("first.txt"), time.After(10*time.Second)))
		})
	}
}

func TestRegistry_AReplacementThatCannotStartStopsAnOldWatcherThatNeverDrains(t *testing.T) {
	rig := newRegistryRig(t)
	require.NoError(t, rig.registry.Watch("/p", "k", nil, []string{"a"}))
	first := rig.nextProc()
	first.drain = first.stopped
	rig.failures["k"] = errStartFailed

	require.ErrorIs(t, rig.registry.Watch("/p", "k", nil, []string{"b"}), errStartFailed)

	select {
	case <-first.stopped:
	case <-time.After(10 * time.Second):
		first.Stop()
		t.Fatal("the old watcher still runs and nothing can reach it")
	}
	<-first.cancelled
}

func TestRegistry_AnExpiredWatchAlsoDropsTheWatcherItWasReplacing(t *testing.T) {
	rig := newRegistryRig(t)
	require.NoError(t, rig.registry.Watch("/p", "k", nil, []string{"a"}))
	first := rig.nextProc()
	<-first.started
	rig.gates["k"] = make(chan struct{})
	replacing := watching(rig.registry, []string{"b"})
	second := rig.nextProc()
	<-second.started
	rig.registry.Unwatch("k")

	(<-rig.timers).fire()

	require.ErrorIs(t, <-replacing, context.Canceled)
	<-first.stopped
	<-first.cancelled
}

func TestRegistry_AFailedReplacementThatWasReplacedKeepsTheOldWatcher(t *testing.T) {
	rig := newRegistryRig(t)
	require.NoError(t, rig.registry.Watch("/p", "k", nil, []string{"a"}))
	first := rig.nextProc()
	<-first.started
	rig.failures["k"], rig.gates["k"] = errStartFailed, make(chan struct{})
	failing := rig.gates["k"]
	second := watching(rig.registry, []string{"b"})
	middle := rig.nextProc()
	<-middle.started
	delete(rig.failures, "k")
	rig.gates["k"] = make(chan struct{})
	third := watching(rig.registry, []string{"c"})
	<-rig.nextProc().started

	close(failing)
	<-middle.returned
	rig.registry.Close()

	require.Error(t, <-second)
	require.Error(t, <-third)
	<-first.stopped
	assert.NotContains(t, rig.journal.all(), "retire:k#1")
}

type revivedProc struct{ *fakeProc }

func (p revivedProc) Revive() { p.journal.add("revive:" + p.name) }

func TestRegistry_WatchingTheSameAgainWakesTheRunningWatcher(t *testing.T) {
	j := &journal{}
	procs := make(chan *fakeProc, 2)
	build := func(
		registry.Spec,
	) (
		registry.Proc,
		error,
	) {
		p := newFakeProc("k", j, nil)
		procs <- p
		return revivedProc{p}, nil
	}
	r := registry.NewRegistry(t.Context(), build, registry.SystemTimer)
	t.Cleanup(r.Close)
	require.NoError(t, r.WatchFolder("/p", "k", nil, nil))
	<-(<-procs).started

	require.NoError(t, r.WatchFolder("/p", "k", nil, nil))
	r.Close()

	assert.Equal(t, []string{"start:k", "revive:k", "stop:k"}, j.all())
}
