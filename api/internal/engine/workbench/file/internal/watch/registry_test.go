package watch_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch"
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
	started  chan struct{}
	stopped  chan struct{}
	stopOnce sync.Once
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
	}
}

func (p *fakeProc) Start(
	_ context.Context,
) error {
	p.journal.add("start:" + p.name)
	close(p.started)
	return p.startErr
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
	registry *watch.Registry
	journal  *journal
	procs    chan *fakeProc
	specs    chan watch.Spec
	timers   chan *fakeTimer
	failures map[string]error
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
		specs:    make(chan watch.Spec, 16),
		timers:   make(chan *fakeTimer, 16),
		failures: map[string]error{},
	}
	build := func(
		spec watch.Spec,
	) (
		watch.Proc,
		error,
	) {
		rig.specs <- spec
		p := newFakeProc(fmt.Sprintf("%s#%d", spec.Key, rig.built.Add(1)), rig.journal, rig.failures[spec.Key])
		rig.procs <- p
		return p, nil
	}
	newTimer := func(
		d time.Duration,
		fn func(),
	) (
		timer watch.Timer,
	) {
		ft := &fakeTimer{d: d, fn: fn}
		rig.timers <- ft
		return ft
	}
	rig.registry = watch.NewRegistry(t.Context(), build, newTimer)
	t.Cleanup(rig.registry.Close)
	return rig
}

func (r *registryRig) nextProc() *fakeProc {
	return <-r.procs
}

func TestRegistry_Watch(t *testing.T) {
	tests := []struct {
		name  string
		globs []string
		owner bool
	}{
		{name: "viewer has no ignore globs", globs: nil, owner: false},
		{name: "owner has ignore globs", globs: []string{"*.log"}, owner: true},
		{name: "empty globs still mark the owner", globs: []string{}, owner: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newRegistryRig(t)

			require.NoError(t, rig.registry.Watch("/p", "k", tt.globs, []string{"a"}))

			spec := <-rig.specs
			assert.Equal(t, watch.Spec{
				Key:            "k",
				Root:           "/p",
				IgnoreGlobs:    tt.globs,
				IgnorePatterns: []string{"a"},
				Owner:          tt.owner,
			}, spec)
			<-rig.nextProc().started
		})
	}
}

func TestRegistry_WatchBuildError(t *testing.T) {
	errBuild := errors.New("bad globs")
	r := watch.NewRegistry(
		t.Context(),
		func(
			watch.Spec,
		) (
			watch.Proc,
			error,
		) {
			return nil, errBuild
		},
		watch.SystemTimer,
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
		first func(r *watch.Registry) error
		again func(r *watch.Registry) error
	}{
		{
			name:  "patterns change",
			first: func(r *watch.Registry) error { return r.Watch("/p", "k", nil, []string{"a"}) },
			again: func(r *watch.Registry) error { return r.Watch("/p", "k", nil, []string{"b"}) },
		},
		{
			name:  "globs change",
			first: func(r *watch.Registry) error { return r.Watch("/p", "k", []string{"a"}, nil) },
			again: func(r *watch.Registry) error { return r.Watch("/p", "k", []string{"b"}, nil) },
		},
		{
			name:  "root changes",
			first: func(r *watch.Registry) error { return r.Watch("/p", "k", nil, nil) },
			again: func(r *watch.Registry) error { return r.Watch("/q", "k", nil, nil) },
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
			assert.Equal(t, []string{"start:k#1", "start:k#2", "stop:k#1"}, rig.journal.all())
		})
	}
}

func TestRegistry_ViewerUnwatchLingers(t *testing.T) {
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

func TestRegistry_OwnerUnwatchStopsAtOnce(t *testing.T) {
	rig := newRegistryRig(t)
	require.NoError(t, rig.registry.Watch("/p", "k", []string{"x"}, nil))
	proc := rig.nextProc()
	<-proc.started

	rig.registry.Unwatch("k")

	<-proc.stopped
	assert.Empty(t, rig.timers)
}

func TestRegistry_UnwatchUnknownKeyIsNoop(t *testing.T) {
	rig := newRegistryRig(t)

	rig.registry.Unwatch("missing")

	assert.Empty(t, rig.timers)
}

func TestRegistry_StartFailureRetiresKey(t *testing.T) {
	rig := newRegistryRig(t)
	rig.failures["k"] = errStartFailed
	require.NoError(t, rig.registry.Watch("/p", "k", nil, nil))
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
	require.ErrorIs(t, rig.registry.Watch("/c", "c", nil, nil), watch.ErrClosed)
	rig.registry.Unwatch("a")
	timer.fire()
}

func TestRegistry_ParentContextCancelStopsEverything(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	j := &journal{}
	procs := make(chan *fakeProc, 1)
	r := watch.NewRegistry(ctx, func(
		spec watch.Spec,
	) (
		watch.Proc,
		error,
	) {
		p := newFakeProc(spec.Key, j, nil)
		procs <- p
		return p, nil
	}, watch.SystemTimer)
	require.NoError(t, r.Watch("/p", "k", nil, nil))
	proc := <-procs
	<-proc.started

	cancel()
	r.Close()

	<-proc.stopped
}

type fixedMatchers struct {
	viewer watch.Matcher
	owner  watch.Matcher
}

func (m fixedMatchers) Viewer(
	_ string,
	_ []string,
) watch.Matcher {
	return m.viewer
}

func (m fixedMatchers) Owner(
	_ string,
	_ []string,
) watch.Matcher {
	return m.owner
}

type readyProc struct {
	watch.Proc
	ready chan struct{}
}

func (p readyProc) Start(
	ctx context.Context,
) error {
	defer close(p.ready)
	return p.Proc.Start(ctx)
}

func watchReady(
	t *testing.T,
	dispatcher watch.Dispatcher,
	matchers watch.Matchers,
	path string,
	globs []string,
) {
	t.Helper()
	ready := make(chan struct{})
	inner := watch.NewTreeProcs(dispatcher, matchers)
	build := func(
		spec watch.Spec,
	) (
		watch.Proc,
		error,
	) {
		proc, err := inner(spec)
		if err != nil {
			return nil, err
		}
		return readyProc{Proc: proc, ready: ready}, nil
	}
	r := watch.NewRegistry(t.Context(), build, watch.SystemTimer)
	t.Cleanup(r.Close)
	require.NoError(t, r.Watch(path, "key", globs, nil))
	<-ready
}

func TestNewTreeProcs(t *testing.T) {
	tests := []struct {
		name      string
		globs     []string
		ignored   string
		delivered string
	}{
		{name: "viewer uses the viewer matcher", globs: nil, ignored: "viewer-skip", delivered: "owner-skip"},
		{name: "owner uses the owner matcher", globs: []string{}, ignored: "owner-skip", delivered: "viewer-skip"},
		{name: "owner applies its globs", globs: []string{"*.log"}, ignored: "a.log", delivered: "a.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			rec := newRecorder()
			matchers := fixedMatchers{
				viewer: namedMatcher{names: []string{"viewer-skip"}},
				owner:  namedMatcher{names: []string{"owner-skip"}},
			}
			watchReady(t, rec, matchers, root, tt.globs)

			write(t, filepath.Join(root, tt.ignored), "x")
			write(t, filepath.Join(root, tt.delivered), "x")
			rec.waitFor(pathIs(tt.delivered))

			_, seen := rec.find(pathIs(tt.ignored))
			assert.False(t, seen)
		})
	}
}

func TestNewTreeProcs_RejectsBadGlob(t *testing.T) {
	rec := newRecorder()
	r := watch.NewRegistry(t.Context(), watch.NewTreeProcs(rec, fixedMatchers{}), watch.SystemTimer)
	t.Cleanup(r.Close)

	err := r.Watch(t.TempDir(), "key", []string{"["}, nil)

	require.Error(t, err)
}

func TestNewTreeProcs_ReportsWorkspaceAuthority(t *testing.T) {
	root := t.TempDir()
	rec := newRecorder()
	watchReady(t, rec, fixedMatchers{viewer: namedMatcher{}}, root, nil)

	write(t, filepath.Join(root, "f.txt"), "x")

	assert.Equal(t, domain.FileChangeEvent{
		Type:      domain.FileChangeCreated,
		Authority: domain.DocumentAuthorityWorkspace,
		Path:      "f.txt",
		WsID:      "key",
	}, rec.waitFor(pathIs("f.txt")))
}
