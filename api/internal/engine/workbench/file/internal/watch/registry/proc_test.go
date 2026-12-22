package registry_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/subtree"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/registry"
)

func fixedSkip(
	skip registry.Matcher,
) func(
	root string,
	patterns []string,
) registry.Matcher {
	return func(
		_ string,
		_ []string,
	) registry.Matcher {
		return skip
	}
}

type readyProc struct {
	registry.Proc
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
	dispatcher subtree.Dispatcher,
	skipFor func(
		root string,
		patterns []string,
	) registry.Matcher,
	globs []string,
	path string,
) {
	t.Helper()
	ready := make(chan struct{})
	inner := registry.NewTreeProcs(dispatcher, skipFor)
	build := func(
		spec registry.Spec,
	) (
		registry.Proc,
		error,
	) {
		proc, err := inner(spec)
		if err != nil {
			return nil, err
		}
		return readyProc{Proc: proc, ready: ready}, nil
	}
	r := registry.NewRegistry(t.Context(), build, registry.SystemTimer)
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
			rec := registry.NewRecorder()
			skipFor := fixedSkip(registry.NamedMatcher{Names: []string{"matcher-skip"}})
			watchReady(t, rec, skipFor, tt.globs, root)

			write(t, filepath.Join(root, tt.ignored), "x")
			write(t, filepath.Join(root, tt.delivered), "x")
			rec.WaitFor(registry.PathIs(tt.delivered))

			_, seen := rec.Find(registry.PathIs(tt.ignored))
			assert.False(t, seen)
		})
	}
}

func TestNewTreeProcs_RejectsBadGlob(t *testing.T) {
	rec := registry.NewRecorder()
	r := registry.NewRegistry(t.Context(), registry.NewTreeProcs(rec, fixedSkip(nil)), registry.SystemTimer)
	t.Cleanup(r.Close)

	err := r.Watch(t.TempDir(), "key", []string{"["}, nil)

	require.Error(t, err)
}

func TestNewTreeProcs_ReportsWorkspaceAuthority(t *testing.T) {
	root := t.TempDir()
	rec := registry.NewRecorder()
	watchReady(t, rec, fixedSkip(registry.NamedMatcher{}), nil, root)

	write(t, filepath.Join(root, "f.txt"), "x")

	assert.Equal(t, filechange.Event{
		Type:      filechange.Created,
		Authority: document.AuthorityWorkspace,
		Path:      "f.txt",
		WsID:      "key",
	}, rec.WaitFor(registry.PathIs("f.txt")))
}

func write(
	t *testing.T,
	path string,
	text string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
}
