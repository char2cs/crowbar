package watch_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
)

var errStartFailed = errors.New("start failed")

type hostProc struct {
	path     string
	emit     func(filechange.Type)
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
	rec      *watch.Recorder
	procs    chan *hostProc
	startErr error
	mu       sync.Mutex
}

func newHostRig(
	t *testing.T,
) (
	rig *hostRig,
) {
	t.Helper()
	rig = &hostRig{rec: watch.NewRecorder(), procs: make(chan *hostProc, 8)}
	rig.host = watch.NewHost(t.Context(), rig.rec, rig.build)
	return rig
}

func (r *hostRig) build(
	path string,
	emit func(filechange.Type),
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
		change filechange.Type
	}{
		{name: "created", change: filechange.Created},
		{name: "modified", change: filechange.Modified},
		{name: "deleted", change: filechange.Deleted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rig := newHostRig(t)
			require.NoError(t, rig.host.Watch("/doc.md"))
			proc := <-rig.procs

			proc.emit(tt.change)

			assert.Equal(t, filechange.Event{
				Type:      tt.change,
				Authority: document.AuthorityHost,
				Path:      "/doc.md",
			}, rig.rec.WaitFor(watch.PathIs("/doc.md")))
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
			rig := newHostRig(t)
			require.NoError(t, rig.host.Watch("/doc.md"))
			proc := <-rig.procs

			tt.end(rig.host)
			<-proc.stops
			proc.emit(filechange.Modified)

			assert.Zero(t, rig.rec.Count(watch.PathIs("/doc.md")))
		})
	}
}

func TestHost_WatchAgainReplacesPrevious(t *testing.T) {
	rig := newHostRig(t)
	require.NoError(t, rig.host.Watch("/doc.md"))
	first := <-rig.procs

	require.NoError(t, rig.host.Watch("/doc.md"))
	second := <-rig.procs
	<-first.stops
	first.emit(filechange.Modified)
	second.emit(filechange.Modified)

	rig.rec.WaitFor(watch.PathIs("/doc.md"))
	assert.Equal(t, 1, rig.rec.Count(watch.PathIs("/doc.md")))
}

func TestHost_UnwatchUnknownPathIsNoop(t *testing.T) {
	rig := newHostRig(t)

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
			err:  fmt.Errorf("open: %w", owner.ErrWatchLimit),
			check: func(
				t *testing.T,
				err error,
			) {
				t.Helper()
				assert.Equal(t, problem.WatchLimit, problem.CodeOf(err))
				assert.ErrorIs(t, err, owner.ErrWatchLimit)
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
			rig := newHostRig(t)
			rig.startErr = tt.err

			err := rig.host.Watch("/doc.md")

			require.Error(t, err)
			tt.check(t, err)
			proc := <-rig.procs
			proc.emit(filechange.Modified)
			assert.Zero(t, rig.rec.Count(watch.PathIs("/doc.md")))
		})
	}
}

func TestHost_WatchAfterCloseFails(t *testing.T) {
	rig := newHostRig(t)
	rig.host.Close()

	err := rig.host.Watch("/doc.md")

	assert.ErrorIs(t, err, owner.ErrClosed)
}

func TestHost_CloseStopsEveryWatch(t *testing.T) {
	rig := newHostRig(t)
	require.NoError(t, rig.host.Watch("/a.md"))
	require.NoError(t, rig.host.Watch("/b.md"))
	a, b := <-rig.procs, <-rig.procs

	rig.host.Close()

	<-a.stops
	<-b.stops
}
