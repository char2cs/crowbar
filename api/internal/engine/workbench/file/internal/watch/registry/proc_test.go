package registry_test

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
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

			write(t, filepath.Join(root, tt.ignored))
			write(t, filepath.Join(root, tt.delivered))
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

	write(t, filepath.Join(root, "f.txt"))

	assert.Equal(t, filechange.Event{
		Type:      filechange.Created,
		Authority: document.AuthorityWorkspace,
		Path:      "f.txt",
		WsID:      "key",
	}, rec.WaitFor(registry.PathIs("f.txt")))
}

func watchFolderReady(
	t *testing.T,
	path string,
) *registry.Recorder {
	t.Helper()
	rec := registry.NewRecorder()
	ready := make(chan struct{})
	inner := registry.NewTreeProcs(rec, fixedSkip(registry.NamedMatcher{}))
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
	require.NoError(t, r.WatchFolder(path, "key", nil, nil))
	<-ready
	return rec
}

type disk struct {
	t    *testing.T
	base string
}

func (d disk) prepare(
	step func(d disk),
) {
	if step != nil {
		step(d)
	}
}

func (d disk) path(
	rel string,
) string {
	return filepath.Join(d.base, rel)
}

func (d disk) mkdir(
	rels ...string,
) {
	d.t.Helper()
	for _, rel := range rels {
		require.NoError(d.t, os.MkdirAll(d.path(rel), 0o700))
	}
}

func (d disk) symlink(
	target string,
	link string,
) {
	d.t.Helper()
	require.NoError(d.t, os.Symlink(target, d.path(link)))
}

func (d disk) rename(
	from string,
	to string,
) {
	d.t.Helper()
	require.NoError(d.t, os.Rename(d.path(from), d.path(to)))
}

func (d disk) remove(
	rel string,
) {
	d.t.Helper()
	require.NoError(d.t, os.RemoveAll(d.path(rel)))
}

func assertWatched(
	t *testing.T,
	rec *registry.Recorder,
	root string,
	rel string,
) {
	t.Helper()
	write(t, filepath.Join(root, rel))
	rec.Next(registry.PathIs(rel))
}

func TestNewTreeProcs_ReportsAFolderThatAppears(t *testing.T) {
	tests := []struct {
		name    string
		root    string
		before  func(d disk)
		appear  func(d disk)
		written string
	}{
		{
			name:    "made later",
			root:    "root",
			appear:  func(d disk) { d.mkdir("root") },
			written: "a.txt",
		},
		{
			name:    "several levels up are missing",
			root:    "a/b/c/root",
			appear:  func(d disk) { d.mkdir("a/b/c/root") },
			written: "a.txt",
		},
		{
			name: "made one level at a time",
			root: "a/b/c/root",
			appear: func(d disk) {
				d.mkdir("a", "a/b", "a/b/c", "a/b/c/root")
			},
			written: "a.txt",
		},
		{
			name:    "moved in with all that is in it",
			root:    "root",
			before:  func(d disk) { d.mkdir("staging/deep/er") },
			appear:  func(d disk) { d.rename("staging", "root") },
			written: "deep/er/a.txt",
		},
		{
			name:    "a link in between is made later",
			root:    "link/root",
			before:  func(d disk) { d.mkdir("target/root") },
			appear:  func(d disk) { d.symlink(d.path("target"), "link") },
			written: "a.txt",
		},
		{
			name:    "a link in between points to nothing yet",
			root:    "link/root",
			before:  func(d disk) { d.symlink(d.path("away/target"), "link") },
			appear:  func(d disk) { d.mkdir("away/target/root") },
			written: "a.txt",
		},
		{
			name: "a relative link in between points to nothing yet",
			root: "in/link/root",
			before: func(d disk) {
				d.mkdir("in")
				d.symlink("../away/target", "in/link")
			},
			appear:  func(d disk) { d.mkdir("away/target/root") },
			written: "a.txt",
		},
		{
			name:   "a file stood in its place",
			root:   "root",
			before: func(d disk) { write(d.t, d.path("root")) },
			appear: func(d disk) {
				d.remove("root")
				d.mkdir("root")
			},
			written: "a.txt",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := disk{t: t, base: t.TempDir()}
			d.prepare(tt.before)
			rec := watchFolderReady(t, d.path(tt.root))

			tt.appear(d)

			rec.Next(registry.Change(".", filechange.Created))
			assertWatched(t, rec, d.path(tt.root), tt.written)
		})
	}
}

func TestNewTreeProcs_FollowsAFolderThatGoesAndReturns(t *testing.T) {
	tests := []struct {
		name  string
		root  string
		leave func(d disk)
		back  func(d disk)
	}{
		{
			name:  "removed and made again",
			root:  "root",
			leave: func(d disk) { d.remove("root") },
			back:  func(d disk) { d.mkdir("root") },
		},
		{
			name:  "removed with several levels above it",
			root:  "a/b/root",
			leave: func(d disk) { d.remove("a") },
			back:  func(d disk) { d.mkdir("a/b/root") },
		},
		{
			name:  "moved away and back",
			root:  "root",
			leave: func(d disk) { d.rename("root", "gone") },
			back:  func(d disk) { d.rename("gone", "root") },
		},
		{
			name:  "a folder far above is renamed away and back",
			root:  "a/b/c/root",
			leave: func(d disk) { d.rename("a", "gone") },
			back:  func(d disk) { d.rename("gone", "a") },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := disk{t: t, base: t.TempDir()}
			root := d.path(tt.root)
			d.mkdir(tt.root)
			rec := watchFolderReady(t, root)
			assertWatched(t, rec, root, "before.txt")

			tt.leave(d)
			rec.Next(registry.Change(".", filechange.Deleted))
			tt.back(d)

			rec.Next(registry.Change(".", filechange.Created))
			assertWatched(t, rec, root, "after.txt")
		})
	}
}

const rounds = 50

func TestNewTreeProcs_SeesEveryReturnOfARemadeFolder(t *testing.T) {
	tests := []struct {
		name  string
		root  string
		taken string
	}{
		{name: "removed and made again", root: "root", taken: "root"},
		{name: "removed with several levels above it", root: "a/b/root", taken: "a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := disk{t: t, base: t.TempDir()}
			d.mkdir(tt.root)
			rec := watchFolderReady(t, d.path(tt.root))

			remakeOften(d, rec, tt.taken, tt.root)
		})
	}
}

func remakeOften(
	d disk,
	rec *registry.Recorder,
	taken string,
	root string,
) {
	d.t.Helper()
	for round := range rounds {
		d.remove(taken)
		rec.Next(registry.Change(".", filechange.Deleted))
		d.mkdir(root)
		rec.Next(registry.Change(".", filechange.Created))
		assertWatched(d.t, rec, d.path(root), strconv.Itoa(round))
	}
}

func TestNewTreeProcs_FollowsALinkPointedElsewhere(t *testing.T) {
	d := disk{t: t, base: t.TempDir()}
	d.mkdir("one/root", "two/root")
	d.symlink(d.path("one"), "link")
	root := d.path("link/root")
	rec := watchFolderReady(t, root)
	assertWatched(t, rec, root, "before.txt")

	d.symlink(d.path("two"), "next")
	d.rename("next", "link")

	rec.Next(registry.Change(".", filechange.Created))
	assertWatched(t, rec, root, "after.txt")
}

func TestNewTreeProcs_WatchesALinkedFolder(t *testing.T) {
	d := disk{t: t, base: t.TempDir()}
	d.mkdir("target")
	d.symlink(d.path("target"), "root")
	root := d.path("root")
	rec := watchFolderReady(t, root)

	assertWatched(t, rec, root, "a.txt")
}

func TestNewTreeProcs_RejectsABadGlobOfAMissingFolder(t *testing.T) {
	rec := registry.NewRecorder()
	r := registry.NewRegistry(t.Context(), registry.NewTreeProcs(rec, fixedSkip(nil)), registry.SystemTimer)
	t.Cleanup(r.Close)

	err := r.WatchFolder(filepath.Join(t.TempDir(), "missing"), "key", []string{"["}, nil)

	require.Error(t, err)
}

func write(
	t *testing.T,
	path string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o600))
}
