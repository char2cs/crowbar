package watch_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch"
)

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
	watchRoot func(r *watch.Registry, path string) error,
	path string,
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
	require.NoError(t, watchRoot(r, path))
	<-ready
}

func TestNewTreeProcs(t *testing.T) {
	tests := []struct {
		name      string
		watch     func(r *watch.Registry, path string) error
		ignored   string
		delivered string
	}{
		{name: "viewer uses the viewer matcher", watch: viewerRoot, ignored: "viewer-skip", delivered: "owner-skip"},
		{name: "owner uses the owner matcher", watch: ownerRoot(nil), ignored: "owner-skip", delivered: "viewer-skip"},
		{name: "owner applies its globs", watch: ownerRoot([]string{"*.log"}), ignored: "a.log", delivered: "a.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			rec := newRecorder()
			matchers := fixedMatchers{
				viewer: namedMatcher{names: []string{"viewer-skip"}},
				owner:  namedMatcher{names: []string{"owner-skip"}},
			}
			watchReady(t, rec, matchers, tt.watch, root)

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

	err := r.WatchOwned(t.TempDir(), "key", []string{"["}, nil)

	require.Error(t, err)
}

func TestNewTreeProcs_ReportsWorkspaceAuthority(t *testing.T) {
	root := t.TempDir()
	rec := newRecorder()
	watchReady(t, rec, fixedMatchers{viewer: namedMatcher{}}, viewerRoot, root)

	write(t, filepath.Join(root, "f.txt"), "x")

	assert.Equal(t, domain.FileChangeEvent{
		Type:      domain.FileChangeCreated,
		Authority: domain.DocumentAuthorityWorkspace,
		Path:      "f.txt",
		WsID:      "key",
	}, rec.waitFor(pathIs("f.txt")))
}

func viewerRoot(
	r *watch.Registry,
	path string,
) error {
	return r.WatchViewer(path, "key", nil)
}

func ownerRoot(
	globs []string,
) func(*watch.Registry, string) error {
	return func(
		r *watch.Registry,
		path string,
	) error {
		return r.WatchOwned(path, "key", globs, nil)
	}
}
