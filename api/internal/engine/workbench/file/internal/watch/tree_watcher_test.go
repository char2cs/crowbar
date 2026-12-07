package watch_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch"
)

type recorder struct {
	mu      sync.Mutex
	changes []domain.FileChangeEvent
	pulse   chan struct{}
}

func newRecorder() *recorder {
	return &recorder{pulse: make(chan struct{}, 1)}
}

func (r *recorder) OnFileChange(
	_ context.Context,
	evt domain.FileChangeEvent,
) {
	r.mu.Lock()
	r.changes = append(r.changes, evt)
	r.mu.Unlock()
	select {
	case r.pulse <- struct{}{}:
	default:
	}
}

func (r *recorder) find(
	match func(domain.FileChangeEvent) bool,
) (
	evt domain.FileChangeEvent,
	found bool,
) {
	r.mu.Lock()
	defer r.mu.Unlock()
	i := slices.IndexFunc(r.changes, match)
	if i < 0 {
		return domain.FileChangeEvent{}, false
	}
	return r.changes[i], true
}

func (r *recorder) count(
	match func(domain.FileChangeEvent) bool,
) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, evt := range r.changes {
		if match(evt) {
			n++
		}
	}
	return n
}

func (r *recorder) waitFor(
	match func(domain.FileChangeEvent) bool,
) domain.FileChangeEvent {
	for {
		if evt, found := r.find(match); found {
			return evt
		}
		<-r.pulse
	}
}

func pathIs(
	rel string,
) func(domain.FileChangeEvent) bool {
	return func(evt domain.FileChangeEvent) bool {
		return evt.Path == rel
	}
}

func under(
	rel string,
) func(domain.FileChangeEvent) bool {
	return func(evt domain.FileChangeEvent) bool {
		return strings.HasPrefix(evt.Path, rel+string(filepath.Separator))
	}
}

func change(
	rel string,
	kind domain.FileChangeType,
) func(domain.FileChangeEvent) bool {
	return func(evt domain.FileChangeEvent) bool {
		return evt.Path == rel && evt.Type == kind
	}
}

type namedMatcher struct {
	names []string
}

func (m namedMatcher) MatchFile(
	absPath string,
) bool {
	return m.matches(absPath)
}

func (m namedMatcher) MatchDir(
	absPath string,
) bool {
	return m.matches(absPath)
}

func (m namedMatcher) matches(
	absPath string,
) bool {
	segments := strings.Split(filepath.ToSlash(absPath), "/")
	return slices.ContainsFunc(segments, m.hasName)
}

func (m namedMatcher) hasName(
	segment string,
) bool {
	return slices.Contains(m.names, segment)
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

func startViewer(
	t *testing.T,
	root string,
	skip watch.Matcher,
) *recorder {
	t.Helper()
	rec := newRecorder()
	w := watch.NewViewerTree("key", root, skip, rec)
	require.NoError(t, w.Start(t.Context()))
	t.Cleanup(w.Stop)
	return rec
}

func startOwner(
	t *testing.T,
	root string,
	globs []string,
	skip watch.Matcher,
) *recorder {
	t.Helper()
	rec := newRecorder()
	w, err := watch.NewOwnerTree("key", root, globs, skip, rec)
	require.NoError(t, err)
	require.NoError(t, w.Start(t.Context()))
	t.Cleanup(w.Stop)
	return rec
}

func TestTreeWatcher_ReportsCreate(t *testing.T) {
	root := t.TempDir()
	rec := startViewer(t, root, namedMatcher{})

	write(t, filepath.Join(root, "new.txt"), "x")

	want := domain.FileChangeEvent{
		Type:      domain.FileChangeCreated,
		Authority: domain.DocumentAuthorityWorkspace,
		Path:      "new.txt",
		WsID:      "key",
	}
	assert.Equal(t, want, rec.waitFor(pathIs("new.txt")))
}

func TestTreeWatcher_ReportsDelete(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "old.txt"), "x")
	rec := startViewer(t, root, namedMatcher{})

	require.NoError(t, os.Remove(filepath.Join(root, "old.txt")))

	rec.waitFor(change("old.txt", domain.FileChangeDeleted))
}

func TestTreeWatcher_FileInNewNestedDirIsReported(t *testing.T) {
	root := t.TempDir()
	rec := startViewer(t, root, namedMatcher{})

	mkdirs(t, root, filepath.Join("a", "b"))
	rec.waitFor(pathIs("a"))
	write(t, filepath.Join(root, "a", "b", "c.txt"), "x")

	rec.waitFor(change(filepath.Join("a", "b", "c.txt"), domain.FileChangeCreated))
}

func TestTreeWatcher_RewriteOfNewFileIsModified(t *testing.T) {
	root := t.TempDir()
	rec := startViewer(t, root, namedMatcher{})
	path := filepath.Join(root, "fresh.txt")

	write(t, path, "v1")
	rec.waitFor(change("fresh.txt", domain.FileChangeCreated))
	write(t, path, "v2")

	rec.waitFor(change("fresh.txt", domain.FileChangeModified))
}

func TestTreeWatcher_SkipsWhatTheMatcherSkips(t *testing.T) {
	tests := []struct {
		name  string
		start func(root string) *recorder
	}{
		{
			name: "viewer",
			start: func(root string) *recorder {
				return startViewer(t, root, namedMatcher{names: []string{"node_modules"}})
			},
		},
		{
			name: "owner",
			start: func(root string) *recorder {
				return startOwner(t, root, nil, namedMatcher{names: []string{"node_modules"}})
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			mkdirs(t, root, filepath.Join("node_modules", "pkg"), "src")
			rec := tc.start(root)

			write(t, filepath.Join(root, "node_modules", "pkg", "index.js"), "x")
			write(t, filepath.Join(root, "src", "main.go"), "x")

			rec.waitFor(pathIs(filepath.Join("src", "main.go")))
			_, seen := rec.find(under("node_modules"))
			assert.False(t, seen)
		})
	}
}

func TestTreeWatcher_DirectoryCreatedAfterStartIsNotFollowedWhenSkipped(t *testing.T) {
	root := t.TempDir()
	rec := startViewer(t, root, namedMatcher{names: []string{"dist"}})

	mkdirs(t, root, "dist")
	write(t, filepath.Join(root, "dist", "out.js"), "x")
	write(t, filepath.Join(root, "sentinel.txt"), "s")

	rec.waitFor(pathIs("sentinel.txt"))
	_, seen := rec.find(under("dist"))
	assert.False(t, seen)
}

func TestTreeWatcher_OwnerReportsDotGitMinusIgnoreGlobs(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, filepath.Join(".git", "objects"))
	rec := startOwner(t, root, []string{".git/objects/**"}, namedMatcher{})

	write(t, filepath.Join(root, ".git", "objects", "ab", "blob"), "x")
	write(t, filepath.Join(root, ".git", "HEAD"), "ref")
	write(t, filepath.Join(root, "sentinel.txt"), "s")

	rec.waitFor(pathIs(filepath.Join(".git", "HEAD")))
	rec.waitFor(pathIs("sentinel.txt"))
	_, seen := rec.find(under(filepath.Join(".git", "objects")))
	assert.False(t, seen)
}

func TestTreeWatcher_ViewerSkipsDotGitWhenTheMatcherDoes(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, ".git")
	rec := startViewer(t, root, namedMatcher{names: []string{".git"}})

	write(t, filepath.Join(root, ".git", "HEAD"), "ref")
	write(t, filepath.Join(root, ".gitattributes"), "x")

	rec.waitFor(pathIs(".gitattributes"))
	_, seen := rec.find(under(".git"))
	assert.False(t, seen)
}

func TestTreeWatcher_MovedFileIsRenamedAtTheOldPathAndCreatedAtTheNew(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "from.txt"), "x")
	rec := startViewer(t, root, namedMatcher{})

	require.NoError(t, os.Rename(filepath.Join(root, "from.txt"), filepath.Join(root, "to.txt")))

	rec.waitFor(change("from.txt", domain.FileChangeRenamed))
	rec.waitFor(change("to.txt", domain.FileChangeCreated))
}

func TestTreeWatcher_BurstOfWritesToOnePathIsOneEvent(t *testing.T) {
	root := t.TempDir()
	rec := startViewer(t, root, namedMatcher{})
	path := filepath.Join(root, "burst.txt")

	for i := range 20 {
		write(t, path, strings.Repeat("x", i+1))
	}
	rec.waitFor(pathIs("burst.txt"))
	write(t, filepath.Join(root, "sentinel.txt"), "s")
	rec.waitFor(pathIs("sentinel.txt"))

	assert.Equal(t, 1, rec.count(pathIs("burst.txt")))
}

func TestTreeWatcher_StopEndsTheLoopAndSilencesEvents(t *testing.T) {
	root := t.TempDir()
	rec := newRecorder()
	w := watch.NewViewerTree("key", root, namedMatcher{}, rec)
	require.NoError(t, w.Start(t.Context()))
	write(t, filepath.Join(root, "before.txt"), "x")
	rec.waitFor(pathIs("before.txt"))

	w.Stop()
	write(t, filepath.Join(root, "after.txt"), "x")

	_, seen := rec.find(pathIs("after.txt"))
	assert.False(t, seen)
}

func TestTreeWatcher_OnlyTheOwnerAppliesIgnoreGlobs(t *testing.T) {
	tests := []struct {
		name     string
		globs    []string
		rel      string
		reported bool
	}{
		{name: "viewer reports a path the owner globs", rel: filepath.Join("build", "out.js"), reported: true},
		{name: "owner skips a directory glob", globs: []string{"build/**"}, rel: filepath.Join("build", "out.js")},
		{name: "owner skips a recursive file glob", globs: []string{"**/*.log"}, rel: filepath.Join("src", "run.log")},
		{name: "owner reports a path no glob matches", globs: []string{"**/*.log"}, rel: filepath.Join("src", "main.go"), reported: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			mkdirs(t, root, filepath.Dir(tc.rel))
			var rec *recorder
			if tc.globs == nil {
				rec = startViewer(t, root, namedMatcher{})
			} else {
				rec = startOwner(t, root, tc.globs, namedMatcher{})
			}

			write(t, filepath.Join(root, tc.rel), "x")
			write(t, filepath.Join(root, "sentinel.txt"), "s")

			rec.waitFor(pathIs("sentinel.txt"))
			_, seen := rec.find(pathIs(tc.rel))
			assert.Equal(t, tc.reported, seen)
		})
	}
}

func TestTreeWatcher_ViewerReportsDotGitWithoutAMatcherEntry(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, ".git")
	rec := startViewer(t, root, namedMatcher{})

	write(t, filepath.Join(root, ".git", "HEAD"), "ref")

	rec.waitFor(pathIs(filepath.Join(".git", "HEAD")))
}

func TestNewOwnerTree_RejectsABadGlob(t *testing.T) {
	_, err := watch.NewOwnerTree("key", t.TempDir(), []string{"[a"}, namedMatcher{}, newRecorder())

	require.ErrorIs(t, err, doublestar.ErrBadPattern)
}

func TestTreeWatcher_StartTwiceIsRefused(t *testing.T) {
	w := watch.NewViewerTree("key", t.TempDir(), namedMatcher{}, newRecorder())
	t.Cleanup(w.Stop)
	require.NoError(t, w.Start(t.Context()))

	require.ErrorIs(t, w.Start(t.Context()), watch.ErrAlreadyStarted)
}

func TestTreeWatcher_StartAfterStopIsRefused(t *testing.T) {
	w := watch.NewViewerTree("key", t.TempDir(), namedMatcher{}, newRecorder())
	w.Stop()

	require.ErrorIs(t, w.Start(t.Context()), context.Canceled)
}

func TestTreeWatcher_StartWithACancelledContextIsRefused(t *testing.T) {
	w := watch.NewViewerTree("key", t.TempDir(), namedMatcher{}, newRecorder())
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	require.ErrorIs(t, w.Start(ctx), context.Canceled)
}

func TestTreeWatcher_StopIsIdempotent(t *testing.T) {
	w := watch.NewViewerTree("key", t.TempDir(), namedMatcher{}, newRecorder())
	require.NoError(t, w.Start(t.Context()))

	w.Stop()

	assert.NotPanics(t, w.Stop)
}

func TestTreeWatcher_StopWithoutStart(t *testing.T) {
	w := watch.NewViewerTree("key", t.TempDir(), namedMatcher{}, newRecorder())

	assert.NotPanics(t, w.Stop)
}

func BenchmarkTreeWatcherWrites(b *testing.B) {
	root := b.TempDir()
	w := watch.NewViewerTree("bench", root, namedMatcher{}, newRecorder())
	require.NoError(b, w.Start(b.Context()))
	defer w.Stop()
	target := filepath.Join(root, "bench.txt")

	b.ResetTimer()
	for range b.N {
		require.NoError(b, os.WriteFile(target, []byte("x"), 0o600))
	}
}
