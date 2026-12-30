//go:build linux

package notify

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/owner"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

func watchList(
	t *testing.T,
	be stream.Backend,
) []string {
	t.Helper()
	switch fb := be.(type) {
	case *treeBackend:
		return fb.fsw.WatchList()
	case *fileBackend:
		return fb.fsw.WatchList()
	}
	require.FailNow(t, "non-darwin builds use the fsnotify backends")
	return nil
}

type tracker interface {
	Created(
		ctx context.Context,
		path string,
	)
}

func openBackend(
	ctx context.Context,
	spec stream.Spec,
) (
	be stream.Backend,
	err error,
) {
	if spec.File {
		return NewFile(spec.Tree)
	}
	return NewTree(ctx, spec)
}

func newTestBackend(
	t *testing.T,
	spec stream.Spec,
) stream.Backend {
	t.Helper()
	be, err := openBackend(t.Context(), spec)
	require.NoError(t, err)
	t.Cleanup(func() { _ = be.Close() })
	return be
}

func trackerOf(
	t *testing.T,
	be stream.Backend,
) tracker {
	t.Helper()
	tr, ok := be.(tracker)
	require.True(t, ok, "tree backends follow directories")
	return tr
}

func TestFsnotifyBackend_SkippedDirsAreNeverWatched(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "node_modules", "pkg"), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0o700))
	skip := func(p string) bool {
		base := filepath.Base(p)
		return base == "node_modules" || base == "dist"
	}
	be := newTestBackend(t, stream.Spec{Tree: dir, Skip: skip})

	watched := watchList(t, be)
	assert.Contains(t, watched, dir, "repo root must be watched")
	assert.Contains(t, watched, filepath.Join(dir, "src"), "non-ignored dir must be watched")
	assert.NotContains(t, watched, filepath.Join(dir, "node_modules"), "a skipped directory must not be watched")
	assert.NotContains(t, watched, filepath.Join(dir, "node_modules", "pkg"), "nor its descendants")

	require.NoError(t, os.MkdirAll(filepath.Join(dir, "dist"), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "lib", "x"), 0o700))
	trackerOf(t, be).Created(t.Context(), filepath.Join(dir, "dist"))
	trackerOf(t, be).Created(t.Context(), filepath.Join(dir, "lib"))

	watched = watchList(t, be)
	assert.NotContains(t, watched, filepath.Join(dir, "dist"), "a skipped directory created later must not be watched")
	assert.Contains(t, watched, filepath.Join(dir, "lib", "x"), "a new directory is watched at every depth")
}

func TestFsnotifyBackend_WalkStopsAtTheNextDirectoryOnceCancelled(t *testing.T) {
	dir := t.TempDir()
	for _, sub := range []string{"a", "b", "c"} {
		require.NoError(t, os.MkdirAll(filepath.Join(dir, sub), 0o700))
	}
	ctx, cancel := context.WithCancel(t.Context())
	var visited []string
	skip := func(p string) bool {
		visited = append(visited, p)
		cancel()
		return false
	}

	be, err := openBackend(ctx, stream.Spec{Tree: dir, Skip: skip})

	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, be)
	assert.Equal(t, []string{dir}, visited, "no directory is visited after the cancel")
}

func TestFsnotifyBackend_FileSpecWatchesOnlyTheParentDirectory(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sub", "deeper"), 0o700))
	be := newTestBackend(t, stream.Spec{Tree: filepath.Join(dir, "a.md"), File: true})

	require.NoError(t, os.Mkdir(filepath.Join(dir, "later"), 0o700))
	trackerOf(t, be).Created(t.Context(), filepath.Join(dir, "later"))

	assert.Equal(t, []string{dir}, watchList(t, be))
}

type drainer interface {
	Drain()
}

func TestFsnotifyBackend_DrainHandsOnTheQueuedEventsAndCloses(t *testing.T) {
	dir := t.TempDir()
	be := newTestBackend(t, stream.Spec{Tree: dir, Skip: func(string) bool { return false }})
	want := []string{
		filepath.Join(dir, "f0"),
		filepath.Join(dir, "f1"),
		filepath.Join(dir, "f2"),
		filepath.Join(dir, "f3"),
	}
	for _, path := range want {
		require.NoError(t, os.WriteFile(path, nil, 0o600))
	}
	d, ok := be.(drainer)
	require.True(t, ok, "tree backends hand on what they hold")

	d.Drain()

	seen := map[string]bool{}
	for evt := range be.Events() {
		seen[evt.Name] = true
	}
	for _, path := range want {
		assert.True(t, seen[path], path)
	}
}

func TestFsnotifyBackend_ADrainThatCannotMarkItsEndKeepsReporting(t *testing.T) {
	dir := t.TempDir()
	be := newTestBackend(t, stream.Spec{Tree: dir, Skip: func(string) bool { return false }})
	d, ok := be.(drainer)
	require.True(t, ok, "tree backends hand on what they hold")
	t.Setenv("TMPDIR", filepath.Join(dir, "missing", "tmp"))

	d.Drain()

	for _, name := range []string{"a", "b"} {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, nil, 0o600))
		awaitEvent(t, be, path)
	}
}

func awaitEvent(
	t *testing.T,
	be stream.Backend,
	path string,
) {
	t.Helper()
	deadline := time.After(10 * time.Second)
	for nextEvent(t, be, deadline).Name != path {
	}
}

func nextEvent(
	t *testing.T,
	be stream.Backend,
	deadline <-chan time.Time,
) (
	evt stream.Event,
) {
	t.Helper()
	select {
	case evt, ok := <-be.Events():
		require.True(t, ok, "the backend stopped reporting")
		return evt
	case <-deadline:
		require.FailNow(t, "no event before the deadline")
	}
	return evt
}

func TestFsnotifyBackend_AnExhaustedLimitRefusesATreeAsTheWatchLimit(t *testing.T) {
	spec := stream.Spec{Tree: t.TempDir(), Skip: func(string) bool { return false }}
	var held syscall.Rlimit
	require.NoError(t, syscall.Getrlimit(syscall.RLIMIT_NOFILE, &held))
	t.Cleanup(func() { require.NoError(t, syscall.Setrlimit(syscall.RLIMIT_NOFILE, &held)) })
	require.NoError(t, syscall.Setrlimit(syscall.RLIMIT_NOFILE, &syscall.Rlimit{Cur: 0, Max: held.Max}))

	_, err := NewTree(t.Context(), spec)

	require.ErrorIs(t, err, owner.ErrWatchLimit)
}

func TestNewTree_PassesOverADirectoryThatVanishesDuringTheWalk(t *testing.T) {
	root := t.TempDir()
	vanishing := filepath.Join(root, "vanishing")
	require.NoError(t, os.Mkdir(vanishing, 0o700))
	removeOnTheWay := func(dir string) bool {
		if dir == vanishing {
			assert.NoError(t, os.Remove(dir))
		}
		return false
	}

	be := newTestBackend(t, stream.Spec{Tree: root, Skip: removeOnTheWay})

	assert.Equal(t, []string{root}, watchList(t, be))
}

func TestNewTree_WithoutATreeWatchesOnlyWhatHoldsItsAnchors(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "below"), 0o700))

	be := newTestBackend(t, stream.Spec{Anchors: []string{filepath.Join(root, "entry")}})

	assert.Equal(t, []string{root}, watchList(t, be))
}
