package subtree_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/subtree"
)

func change(
	rel string,
	kind filechange.Type,
) func(filechange.Event) bool {
	return func(evt filechange.Event) bool {
		return evt.Path == rel && evt.Type == kind
	}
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

func mkdirs(
	t *testing.T,
	root string,
	rels ...string,
) {
	t.Helper()
	for _, rel := range rels {
		require.NoError(t, os.MkdirAll(filepath.Join(root, rel), 0o700))
	}
}

func startTree(
	t *testing.T,
	root string,
	globs []string,
	skip subtree.Matcher,
) *subtree.Recorder {
	t.Helper()
	rec := subtree.NewRecorder()
	w, err := subtree.New("key", root, globs, skip, model.ReportChanges, rec, subtree.Anchor{})
	require.NoError(t, err)
	require.NoError(t, w.Start(t.Context()))
	t.Cleanup(w.Stop)
	return rec
}

func newIdleTree(
	t *testing.T,
	root string,
	rec subtree.Dispatcher,
) *subtree.Watcher {
	t.Helper()
	w, err := subtree.New("key", root, nil, subtree.NamedMatcher{}, model.ReportChanges, rec, subtree.Anchor{})
	require.NoError(t, err)
	return w
}

func TestTreeWatcher_ReportsCreate(t *testing.T) {
	root := t.TempDir()
	rec := startTree(t, root, nil, subtree.NamedMatcher{})

	write(t, filepath.Join(root, "new.txt"), "x")

	want := filechange.Event{
		Type:      filechange.Created,
		Authority: document.AuthorityWorkspace,
		Path:      "new.txt",
		WsID:      "key",
	}
	assert.Equal(t, want, rec.WaitFor(subtree.PathIs("new.txt")))
}

func TestTreeWatcher_ReportsDelete(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "old.txt"), "x")
	rec := startTree(t, root, nil, subtree.NamedMatcher{})

	require.NoError(t, os.Remove(filepath.Join(root, "old.txt")))

	rec.WaitFor(change("old.txt", filechange.Deleted))
}

func TestTreeWatcher_FileInNewNestedDirIsReported(t *testing.T) {
	root := t.TempDir()
	rec := startTree(t, root, nil, subtree.NamedMatcher{})

	mkdirs(t, root, filepath.Join("a", "b"))
	rec.WaitFor(subtree.PathIs("a"))
	write(t, filepath.Join(root, "a", "b", "c.txt"), "x")

	rec.WaitFor(change(filepath.Join("a", "b", "c.txt"), filechange.Created))
}

func TestTreeWatcher_RewriteOfNewFileIsModified(t *testing.T) {
	root := t.TempDir()
	rec := startTree(t, root, nil, subtree.NamedMatcher{})
	path := filepath.Join(root, "fresh.txt")

	write(t, path, "v1")
	rec.WaitFor(change("fresh.txt", filechange.Created))
	write(t, path, "v2")

	rec.WaitFor(change("fresh.txt", filechange.Modified))
}

func TestTreeWatcher_SkipsWhatTheMatcherSkips(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, filepath.Join("node_modules", "pkg"), "src")
	rec := startTree(t, root, nil, subtree.NamedMatcher{Names: []string{"node_modules"}})

	write(t, filepath.Join(root, "node_modules", "pkg", "index.js"), "x")
	write(t, filepath.Join(root, "src", "main.go"), "x")

	rec.WaitFor(subtree.PathIs(filepath.Join("src", "main.go")))
	_, seen := rec.Find(subtree.Under("node_modules"))
	assert.False(t, seen)
}

func TestTreeWatcher_DirectoryCreatedAfterStartIsNotFollowedWhenSkipped(t *testing.T) {
	root := t.TempDir()
	rec := startTree(t, root, nil, subtree.NamedMatcher{Names: []string{"dist"}})

	mkdirs(t, root, "dist")
	write(t, filepath.Join(root, "dist", "out.js"), "x")
	write(t, filepath.Join(root, "sentinel.txt"), "s")

	rec.WaitFor(subtree.PathIs("sentinel.txt"))
	_, seen := rec.Find(subtree.Under("dist"))
	assert.False(t, seen)
}

func TestTreeWatcher_ReportsDotGitMinusIgnoreGlobs(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, filepath.Join(".git", "objects"))
	rec := startTree(t, root, []string{".git/objects/**"}, subtree.NamedMatcher{})

	write(t, filepath.Join(root, ".git", "objects", "ab", "blob"), "x")
	write(t, filepath.Join(root, ".git", "HEAD"), "ref")
	write(t, filepath.Join(root, "sentinel.txt"), "s")

	rec.WaitFor(subtree.PathIs(filepath.Join(".git", "HEAD")))
	rec.WaitFor(subtree.PathIs("sentinel.txt"))
	_, seen := rec.Find(subtree.Under(filepath.Join(".git", "objects")))
	assert.False(t, seen)
}

func TestTreeWatcher_SkipsDotGitWhenTheMatcherDoes(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, ".git")
	rec := startTree(t, root, nil, subtree.NamedMatcher{Names: []string{".git"}})

	write(t, filepath.Join(root, ".git", "HEAD"), "ref")
	write(t, filepath.Join(root, ".gitattributes"), "x")

	rec.WaitFor(subtree.PathIs(".gitattributes"))
	_, seen := rec.Find(subtree.Under(".git"))
	assert.False(t, seen)
}

func TestTreeWatcher_MovedFileIsRenamedAtTheOldPathAndCreatedAtTheNew(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "from.txt"), "x")
	rec := startTree(t, root, nil, subtree.NamedMatcher{})

	require.NoError(t, os.Rename(filepath.Join(root, "from.txt"), filepath.Join(root, "to.txt")))

	rec.WaitFor(change("from.txt", filechange.Renamed))
	rec.WaitFor(change("to.txt", filechange.Created))
}

func TestTreeWatcher_BurstOfWritesToOnePathIsOneEvent(t *testing.T) {
	root := t.TempDir()
	rec := startTree(t, root, nil, subtree.NamedMatcher{})
	path := filepath.Join(root, "burst.txt")

	for i := range 20 {
		write(t, path, strings.Repeat("x", i+1))
	}
	rec.WaitFor(subtree.PathIs("burst.txt"))
	write(t, filepath.Join(root, "sentinel.txt"), "s")
	rec.WaitFor(subtree.PathIs("sentinel.txt"))

	assert.Equal(t, 1, rec.Count(subtree.PathIs("burst.txt")))
}

func TestTreeWatcher_StopEndsTheLoopAndSilencesEvents(t *testing.T) {
	root := t.TempDir()
	rec := subtree.NewRecorder()
	w := newIdleTree(t, root, rec)
	require.NoError(t, w.Start(t.Context()))
	write(t, filepath.Join(root, "before.txt"), "x")
	rec.WaitFor(subtree.PathIs("before.txt"))

	w.Stop()
	write(t, filepath.Join(root, "after.txt"), "x")

	_, seen := rec.Find(subtree.PathIs("after.txt"))
	assert.False(t, seen)
}

func TestTreeWatcher_RetireEndsTheLoopAndMayBeRepeated(t *testing.T) {
	root := t.TempDir()
	rec := subtree.NewRecorder()
	w := newIdleTree(t, root, rec)
	require.NoError(t, w.Start(t.Context()))

	w.Retire()
	assert.NotPanics(t, w.Retire)
	write(t, filepath.Join(root, "after.txt"), "x")

	_, seen := rec.Find(subtree.PathIs("after.txt"))
	assert.False(t, seen)
}

func TestTreeWatcher_RetireBeforeStartRefusesTheStart(t *testing.T) {
	w := newIdleTree(t, t.TempDir(), subtree.NewRecorder())
	w.Retire()

	require.ErrorIs(t, w.Start(t.Context()), context.Canceled)
}

func TestTreeWatcher_AppliesIgnoreGlobs(t *testing.T) {
	tests := []struct {
		name     string
		globs    []string
		rel      string
		reported bool
	}{
		{name: "no globs reports everything", rel: filepath.Join("build", "out.js"), reported: true},
		{name: "skips a directory glob", globs: []string{"build/**"}, rel: filepath.Join("build", "out.js")},
		{name: "skips a recursive file glob", globs: []string{"**/*.log"}, rel: filepath.Join("src", "run.log")},
		{name: "reports a path no glob matches", globs: []string{"**/*.log"}, rel: filepath.Join("src", "main.go"), reported: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			mkdirs(t, root, filepath.Dir(tc.rel))
			rec := startTree(t, root, tc.globs, subtree.NamedMatcher{})

			write(t, filepath.Join(root, tc.rel), "x")
			write(t, filepath.Join(root, "sentinel.txt"), "s")

			rec.WaitFor(subtree.PathIs("sentinel.txt"))
			_, seen := rec.Find(subtree.PathIs(tc.rel))
			assert.Equal(t, tc.reported, seen)
		})
	}
}

func TestTreeWatcher_ReportsDotGitWithoutAMatcherEntry(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, ".git")
	rec := startTree(t, root, nil, subtree.NamedMatcher{})

	write(t, filepath.Join(root, ".git", "HEAD"), "ref")

	rec.WaitFor(subtree.PathIs(filepath.Join(".git", "HEAD")))
}

func TestNewTree_RejectsABadGlob(t *testing.T) {
	_, err := subtree.New("key", t.TempDir(), []string{"[a"}, subtree.NamedMatcher{}, model.ReportChanges, subtree.NewRecorder(), subtree.Anchor{})

	require.ErrorIs(t, err, doublestar.ErrBadPattern)
}

func TestTreeWatcher_StartTwiceIsRefused(t *testing.T) {
	w := newIdleTree(t, t.TempDir(), subtree.NewRecorder())
	t.Cleanup(w.Stop)
	require.NoError(t, w.Start(t.Context()))

	require.ErrorIs(t, w.Start(t.Context()), owner.ErrAlreadyStarted)
}

func TestTreeWatcher_StartAfterStopIsRefused(t *testing.T) {
	w := newIdleTree(t, t.TempDir(), subtree.NewRecorder())
	w.Stop()

	require.ErrorIs(t, w.Start(t.Context()), context.Canceled)
}

func TestTreeWatcher_StartWithACancelledContextIsRefused(t *testing.T) {
	w := newIdleTree(t, t.TempDir(), subtree.NewRecorder())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	require.ErrorIs(t, w.Start(ctx), context.Canceled)
}

func TestTreeWatcher_StopIsIdempotent(t *testing.T) {
	w := newIdleTree(t, t.TempDir(), subtree.NewRecorder())
	require.NoError(t, w.Start(t.Context()))

	w.Stop()

	assert.NotPanics(t, w.Stop)
}

func TestTreeWatcher_StopWithoutStart(t *testing.T) {
	w := newIdleTree(t, t.TempDir(), subtree.NewRecorder())

	assert.NotPanics(t, w.Stop)
}

func BenchmarkTreeWatcherWrites(b *testing.B) {
	root := b.TempDir()
	w, err := subtree.New("bench", root, nil, subtree.NamedMatcher{}, model.ReportChanges, subtree.NewRecorder(), subtree.Anchor{})
	require.NoError(b, err)
	require.NoError(b, w.Start(b.Context()))
	defer w.Stop()
	target := filepath.Join(root, "bench.txt")

	b.ResetTimer()
	for range b.N {
		require.NoError(b, os.WriteFile(target, []byte("x"), 0o600))
	}
}

func anchored(
	moved chan<- struct{},
	entries ...string,
) subtree.Anchor {
	return subtree.Anchor{Entries: entries, Moved: func() {
		select {
		case moved <- struct{}{}:
		default:
		}
	}}
}

func TestTreeWatcher_ReportsAMoveOfAnAnchoredEntry(t *testing.T) {
	tests := []struct {
		name string
		from string
	}{
		{name: "an entry above the root", from: "above"},
		{name: "the root itself", from: "above/root"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			base := t.TempDir()
			root := filepath.Join(base, "above", "root")
			mkdirs(t, base, "above/root")
			moved := make(chan struct{}, 1)
			anchor := anchored(moved, filepath.Join(base, "above"), root)
			rec := subtree.NewRecorder()
			w, err := subtree.New("key", root, nil, subtree.NamedMatcher{}, model.ReportChanges, rec, anchor)
			require.NoError(t, err)
			require.NoError(t, w.Start(t.Context()))
			t.Cleanup(w.Stop)

			require.NoError(t, os.Rename(filepath.Join(base, tt.from), filepath.Join(base, "gone")))

			<-moved
		})
	}
}

func TestTreeWatcher_KeepsWhatIsBesideTheRootToItself(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	mkdirs(t, base, "root")
	rec := subtree.NewRecorder()
	anchor := subtree.Anchor{Entries: []string{root}, Moved: func() {}}
	w, err := subtree.New("key", root, nil, subtree.NamedMatcher{}, model.ReportChanges, rec, anchor)
	require.NoError(t, err)
	require.NoError(t, w.Start(t.Context()))
	t.Cleanup(w.Stop)

	write(t, filepath.Join(base, "beside.txt"), "x")
	write(t, filepath.Join(root, "inside.txt"), "x")
	rec.WaitFor(subtree.PathIs("inside.txt"))

	_, seen := rec.Find(subtree.PathIs("../beside.txt"))
	assert.False(t, seen)
}
