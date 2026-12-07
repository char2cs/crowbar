package watch_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch"
)

type hostProc struct {
	path     string
	emit     func(domain.FileChangeType)
	startErr error
	started  chan struct{}
	stops    chan struct{}
}

func (p *hostProc) Start(
	_ context.Context,
) error {
	close(p.started)
	return p.startErr
}

func (p *hostProc) Stop() {
	p.stops <- struct{}{}
}

type hostRig struct {
	host     *watch.Host
	rec      *recorder
	procs    chan *hostProc
	startErr error
	mu       sync.Mutex
}

func newHostRig() (
	rig *hostRig,
) {
	rig = &hostRig{rec: newRecorder(), procs: make(chan *hostProc, 8)}
	rig.host = watch.NewHost(rig.rec, rig.build)
	return rig
}

func (r *hostRig) build(
	path string,
	emit func(domain.FileChangeType),
) (
	p watch.Proc,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	hp := &hostProc{
		path:     path,
		emit:     emit,
		startErr: r.startErr,
		started:  make(chan struct{}),
		stops:    make(chan struct{}, 4),
	}
	r.procs <- hp
	return hp
}

func TestHost_EmitsHostAuthorityEvents(t *testing.T) {
	tests := []struct {
		name   string
		change domain.FileChangeType
	}{
		{name: "created", change: domain.FileChangeCreated},
		{name: "modified", change: domain.FileChangeModified},
		{name: "deleted", change: domain.FileChangeDeleted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newHostRig()
			require.NoError(t, rig.host.Watch(t.Context(), "/doc.md"))
			proc := <-rig.procs

			proc.emit(tt.change)

			assert.Equal(t, domain.FileChangeEvent{
				Type:      tt.change,
				Authority: domain.DocumentAuthorityHost,
				Path:      "/doc.md",
			}, rig.rec.waitFor(pathIs("/doc.md")))
		})
	}
}

func TestHost_StaleEmitsAreDropped(t *testing.T) {
	tests := []struct {
		name string
		end  func(h *watch.Host)
	}{
		{name: "after unwatch", end: func(h *watch.Host) { h.Unwatch("/doc.md") }},
		{name: "after close", end: func(h *watch.Host) { h.Close() }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newHostRig()
			require.NoError(t, rig.host.Watch(t.Context(), "/doc.md"))
			proc := <-rig.procs

			tt.end(rig.host)
			<-proc.stops
			proc.emit(domain.FileChangeModified)

			assert.Zero(t, rig.rec.count(pathIs("/doc.md")))
		})
	}
}

func TestHost_WatchAgainReplacesPrevious(t *testing.T) {
	rig := newHostRig()
	require.NoError(t, rig.host.Watch(t.Context(), "/doc.md"))
	first := <-rig.procs

	require.NoError(t, rig.host.Watch(t.Context(), "/doc.md"))
	second := <-rig.procs
	<-first.stops
	first.emit(domain.FileChangeModified)
	second.emit(domain.FileChangeModified)

	rig.rec.waitFor(pathIs("/doc.md"))
	assert.Equal(t, 1, rig.rec.count(pathIs("/doc.md")))
}

func TestHost_UnwatchUnknownPathIsNoop(t *testing.T) {
	rig := newHostRig()

	rig.host.Unwatch("/missing")

	assert.Empty(t, rig.procs)
}

func TestHost_StartFailure(t *testing.T) {
	tests := []struct {
		name  string
		err   error
		check func(t *testing.T, err error)
	}{
		{
			name: "watch limit becomes the problem",
			err:  fmt.Errorf("open: %w", watch.ErrWatchLimit),
			check: func(
				t *testing.T,
				err error,
			) {
				t.Helper()
				assert.Equal(t, problem.WatchLimit, problem.CodeOf(err))
				assert.ErrorIs(t, err, watch.ErrWatchLimit)
			},
		},
		{
			name: "other errors are wrapped",
			err:  errStartFailed,
			check: func(
				t *testing.T,
				err error,
			) {
				t.Helper()
				require.ErrorIs(t, err, errStartFailed)
				assert.NotEqual(t, problem.WatchLimit, problem.CodeOf(err))
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newHostRig()
			rig.startErr = tt.err

			err := rig.host.Watch(t.Context(), "/doc.md")

			require.Error(t, err)
			tt.check(t, err)
			proc := <-rig.procs
			proc.emit(domain.FileChangeModified)
			assert.Zero(t, rig.rec.count(pathIs("/doc.md")))
		})
	}
}

func TestHost_WatchAfterCloseFails(t *testing.T) {
	rig := newHostRig()
	rig.host.Close()

	err := rig.host.Watch(t.Context(), "/doc.md")

	assert.ErrorIs(t, err, watch.ErrClosed)
}

func TestHost_CloseStopsEveryWatch(t *testing.T) {
	rig := newHostRig()
	require.NoError(t, rig.host.Watch(t.Context(), "/a.md"))
	require.NoError(t, rig.host.Watch(t.Context(), "/b.md"))
	a, b := <-rig.procs, <-rig.procs

	rig.host.Close()

	<-a.stops
	<-b.stops
}

func TestHost_FollowsRealFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "doc.md")
	require.NoError(t, os.WriteFile(path, []byte("a"), 0o600))
	rec := newRecorder()
	host := watch.NewHost(rec, watch.NewFileProc)
	t.Cleanup(host.Close)
	require.NoError(t, host.Watch(t.Context(), path))

	require.NoError(t, os.WriteFile(path, []byte("b"), 0o600))

	evt := rec.waitFor(pathIs(path))
	assert.Equal(t, domain.DocumentAuthorityHost, evt.Authority)
}
