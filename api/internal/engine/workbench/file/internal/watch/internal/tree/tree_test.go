package tree_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/failure"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/fake"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/tree"
)

func change(
	rel string,
	kind domain.FileChangeType,
) func(domain.FileChangeEvent) bool {
	return func(evt domain.FileChangeEvent) bool {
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
	skip tree.Matcher,
) *fake.Recorder {
	t.Helper()
	rec := fake.NewRecorder()
	w, err := tree.New("key", root, globs, skip, rec)
	require.NoError(t, err)
	require.NoError(t, w.Start(t.Context()))
	t.Cleanup(w.Stop)
	return rec
}

func newIdleTree(
	t *testing.T,
	root string,
	rec tree.Dispatcher,
) *tree.Watcher {
	t.Helper()
	w, err := tree.New("key", root, nil, fake.NamedMatcher{}, rec)
	require.NoError(t, err)
	return w
}

func TestTreeWatcher_ReportsCreate(t *testing.T) {
	root := t.TempDir()
	rec := startTree(t, root, nil, fake.NamedMatcher{})

	write(t, filepath.Join(root, "new.txt"), "x")

	want := domain.FileChangeEvent{
		Type:      domain.FileChangeCreated,
		Authority: domain.DocumentAuthorityWorkspace,
		Path:      "new.txt",
		WsID:      "key",
	}
	assert.Equal(t, want, rec.WaitFor(fake.PathIs("new.txt")))
}

func TestTreeWatcher_ReportsDelete(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "old.txt"), "x")
	rec := startTree(t, root, nil, fake.NamedMatcher{})

	require.NoError(t, os.Remove(filepath.Join(root, "old.txt")))

	rec.WaitFor(change("old.txt", domain.FileChangeDeleted))
}

func TestTreeWatcher_FileInNewNestedDirIsReported(t *testing.T) {
	root := t.TempDir()
	rec := startTree(t, root, nil, fake.NamedMatcher{})

	mkdirs(t, root, filepath.Join("a", "b"))
	rec.WaitFor(fake.PathIs("a"))
	write(t, filepath.Join(root, "a", "b", "c.txt"), "x")

	rec.WaitFor(change(filepath.Join("a", "b", "c.txt"), domain.FileChangeCreated))
}

func TestTreeWatcher_RewriteOfNewFileIsModified(t *testing.T) {
	root := t.TempDir()
	rec := startTree(t, root, nil, fake.NamedMatcher{})
	path := filepath.Join(root, "fresh.txt")

	write(t, path, "v1")
	rec.WaitFor(change("fresh.txt", domain.FileChangeCreated))
	write(t, path, "v2")

	rec.WaitFor(change("fresh.txt", domain.FileChangeModified))
}

func TestTreeWatcher_SkipsWhatTheMatcherSkips(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, filepath.Join("node_modules", "pkg"), "src")
	rec := startTree(t, root, nil, fake.NamedMatcher{Names: []string{"node_modules"}})

	write(t, filepath.Join(root, "node_modules", "pkg", "index.js"), "x")
	write(t, filepath.Join(root, "src", "main.go"), "x")

	rec.WaitFor(fake.PathIs(filepath.Join("src", "main.go")))
	_, seen := rec.Find(fake.Under("node_modules"))
	assert.False(t, seen)
}

func TestTreeWatcher_DirectoryCreatedAfterStartIsNotFollowedWhenSkipped(t *testing.T) {
	root := t.TempDir()
	rec := startTree(t, root, nil, fake.NamedMatcher{Names: []string{"dist"}})

	mkdirs(t, root, "dist")
	write(t, filepath.Join(root, "dist", "out.js"), "x")
	write(t, filepath.Join(root, "sentinel.txt"), "s")

	rec.WaitFor(fake.PathIs("sentinel.txt"))
	_, seen := rec.Find(fake.Under("dist"))
	assert.False(t, seen)
}

func TestTreeWatcher_ReportsDotGitMinusIgnoreGlobs(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, filepath.Join(".git", "objects"))
	rec := startTree(t, root, []string{".git/objects/**"}, fake.NamedMatcher{})

	write(t, filepath.Join(root, ".git", "objects", "ab", "blob"), "x")
	write(t, filepath.Join(root, ".git", "HEAD"), "ref")
	write(t, filepath.Join(root, "sentinel.txt"), "s")

	rec.WaitFor(fake.PathIs(filepath.Join(".git", "HEAD")))
	rec.WaitFor(fake.PathIs("sentinel.txt"))
	_, seen := rec.Find(fake.Under(filepath.Join(".git", "objects")))
	assert.False(t, seen)
}

func TestTreeWatcher_SkipsDotGitWhenTheMatcherDoes(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, ".git")
	rec := startTree(t, root, nil, fake.NamedMatcher{Names: []string{".git"}})

	write(t, filepath.Join(root, ".git", "HEAD"), "ref")
	write(t, filepath.Join(root, ".gitattributes"), "x")

	rec.WaitFor(fake.PathIs(".gitattributes"))
	_, seen := rec.Find(fake.Under(".git"))
	assert.False(t, seen)
}

func TestTreeWatcher_MovedFileIsRenamedAtTheOldPathAndCreatedAtTheNew(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "from.txt"), "x")
	rec := startTree(t, root, nil, fake.NamedMatcher{})

	require.NoError(t, os.Rename(filepath.Join(root, "from.txt"), filepath.Join(root, "to.txt")))

	rec.WaitFor(change("from.txt", domain.FileChangeRenamed))
	rec.WaitFor(change("to.txt", domain.FileChangeCreated))
}

func TestTreeWatcher_BurstOfWritesToOnePathIsOneEvent(t *testing.T) {
	root := t.TempDir()
	rec := startTree(t, root, nil, fake.NamedMatcher{})
	path := filepath.Join(root, "burst.txt")

	for i := range 20 {
		write(t, path, strings.Repeat("x", i+1))
	}
	rec.WaitFor(fake.PathIs("burst.txt"))
	write(t, filepath.Join(root, "sentinel.txt"), "s")
	rec.WaitFor(fake.PathIs("sentinel.txt"))

	assert.Equal(t, 1, rec.Count(fake.PathIs("burst.txt")))
}

func TestTreeWatcher_StopEndsTheLoopAndSilencesEvents(t *testing.T) {
	root := t.TempDir()
	rec := fake.NewRecorder()
	w := newIdleTree(t, root, rec)
	require.NoError(t, w.Start(t.Context()))
	write(t, filepath.Join(root, "before.txt"), "x")
	rec.WaitFor(fake.PathIs("before.txt"))

	w.Stop()
	write(t, filepath.Join(root, "after.txt"), "x")

	_, seen := rec.Find(fake.PathIs("after.txt"))
	assert.False(t, seen)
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
			rec := startTree(t, root, tc.globs, fake.NamedMatcher{})

			write(t, filepath.Join(root, tc.rel), "x")
			write(t, filepath.Join(root, "sentinel.txt"), "s")

			rec.WaitFor(fake.PathIs("sentinel.txt"))
			_, seen := rec.Find(fake.PathIs(tc.rel))
			assert.Equal(t, tc.reported, seen)
		})
	}
}

func TestTreeWatcher_ReportsDotGitWithoutAMatcherEntry(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, ".git")
	rec := startTree(t, root, nil, fake.NamedMatcher{})

	write(t, filepath.Join(root, ".git", "HEAD"), "ref")

	rec.WaitFor(fake.PathIs(filepath.Join(".git", "HEAD")))
}

func TestNewTree_RejectsABadGlob(t *testing.T) {
	_, err := tree.New("key", t.TempDir(), []string{"[a"}, fake.NamedMatcher{}, fake.NewRecorder())

	require.ErrorIs(t, err, doublestar.ErrBadPattern)
}

func TestTreeWatcher_StartTwiceIsRefused(t *testing.T) {
	w := newIdleTree(t, t.TempDir(), fake.NewRecorder())
	t.Cleanup(w.Stop)
	require.NoError(t, w.Start(t.Context()))

	require.ErrorIs(t, w.Start(t.Context()), failure.ErrAlreadyStarted)
}

func TestTreeWatcher_StartAfterStopIsRefused(t *testing.T) {
	w := newIdleTree(t, t.TempDir(), fake.NewRecorder())
	w.Stop()

	require.ErrorIs(t, w.Start(t.Context()), context.Canceled)
}

func TestTreeWatcher_StartWithACancelledContextIsRefused(t *testing.T) {
	w := newIdleTree(t, t.TempDir(), fake.NewRecorder())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	require.ErrorIs(t, w.Start(ctx), context.Canceled)
}

func TestTreeWatcher_StopIsIdempotent(t *testing.T) {
	w := newIdleTree(t, t.TempDir(), fake.NewRecorder())
	require.NoError(t, w.Start(t.Context()))

	w.Stop()

	assert.NotPanics(t, w.Stop)
}

func TestTreeWatcher_StopWithoutStart(t *testing.T) {
	w := newIdleTree(t, t.TempDir(), fake.NewRecorder())

	assert.NotPanics(t, w.Stop)
}

func BenchmarkTreeWatcherWrites(b *testing.B) {
	root := b.TempDir()
	w, err := tree.New("bench", root, nil, fake.NamedMatcher{}, fake.NewRecorder())
	require.NoError(b, err)
	require.NoError(b, w.Start(b.Context()))
	defer w.Stop()
	target := filepath.Join(root, "bench.txt")

	b.ResetTimer()
	for range b.N {
		require.NoError(b, os.WriteFile(target, []byte("x"), 0o600))
	}
}
