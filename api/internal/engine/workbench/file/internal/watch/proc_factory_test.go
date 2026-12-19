package watch_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch"
)

type fixedMatchers struct {
	skip watch.Matcher
}

func (m fixedMatchers) Skip(
	_ string,
	_ []string,
) watch.Matcher {
	return m.skip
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
	globs []string,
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
		{name: "uses the matcher", ignored: "matcher-skip", delivered: "a.txt"},
		{name: "applies its globs", globs: []string{"*.log"}, ignored: "a.log", delivered: "a.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			rec := newRecorder()
			matchers := fixedMatchers{skip: namedMatcher{names: []string{"matcher-skip"}}}
			watchReady(t, rec, matchers, tt.globs, root)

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
	watchReady(t, rec, fixedMatchers{skip: namedMatcher{}}, nil, root)

	write(t, filepath.Join(root, "f.txt"), "x")

	assert.Equal(t, filechange.Event{
		Type:      filechange.Created,
		Authority: document.AuthorityWorkspace,
		Path:      "f.txt",
		WsID:      "key",
	}, rec.waitFor(pathIs("f.txt")))
}
