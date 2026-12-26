package file_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

func TestDefaultExcludeNames(t *testing.T) {
	assert.ElementsMatch(t, []string{".git", ".svn", ".hg", "CVS", ".DS_Store"}, file.DefaultExcludeNames())
}

func TestCanonical_ResolvesExistingAncestor(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.Mkdir(filepath.Join(root, "real"), 0o755))
	require.NoError(t, os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "link")))

	cases := []struct {
		name string
		path string
		want string
	}{
		{"existing link resolves", filepath.Join(root, "link"), filepath.Join(root, "real")},
		{"missing tail keeps its name", filepath.Join(root, "link", "missing.txt"), filepath.Join(root, "real", "missing.txt")},
		{"unclean path is cleaned", filepath.Join(root, "real", ".", "..", "real"), filepath.Join(root, "real")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, file.Canonical(tc.path))
		})
	}
}

func TestLocate_ReportsRootsContainingPath(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "sub"), 0o755))
	other := t.TempDir()

	cases := []struct {
		name  string
		path  string
		roots []string
		hits  []int
	}{
		{"path under the root", filepath.Join(root, "sub"), []string{root}, []int{0}},
		{"path under a later root", filepath.Join(root, "sub"), []string{other, root}, []int{1}},
		{"path outside every root", other, []string{root}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hits, _ := file.Locate(tc.path, tc.roots)
			assert.Equal(t, tc.hits, hits)
		})
	}
}

const lockDeadline = 10 * time.Second

type treeChange struct {
	name  string
	apply func(
		engine *file.Engine,
		root string,
	) error
	moved string
}

func treeChanges() []treeChange {
	return []treeChange{
		{name: "rename of the file", moved: "dir/g", apply: func(
			engine *file.Engine,
			root string,
		) error {
			return engine.Rename(root, "dir/f", "dir/g")
		}},
		{name: "rename of its folder", moved: "other/f", apply: func(
			engine *file.Engine,
			root string,
		) error {
			return engine.Rename(root, "dir", "other")
		}},
		{name: "delete of the file", apply: func(
			engine *file.Engine,
			root string,
		) error {
			return engine.Delete(root, "dir/f")
		}},
		{name: "delete of its folder", apply: func(
			engine *file.Engine,
			root string,
		) error {
			return engine.Delete(root, "dir")
		}},
	}
}

type savedFile struct {
	engine  *file.Engine
	root    string
	spelled string
	onDisk  string
	base    string
}

func newSavedFile(
	t *testing.T,
) savedFile {
	t.Helper()
	engine, _ := newEngine(t)
	real := t.TempDir()
	root := filepath.Join(t.TempDir(), "root")
	require.NoError(t, os.Symlink(real, root))
	require.NoError(t, os.Mkdir(filepath.Join(root, "dir"), 0o700))
	writeFile(t, root, "dir/f", "read")
	read, err := engine.ReadContent(root, "dir/f")
	require.NoError(t, err)
	spelled := filepath.Join(root, "dir", "f")
	return savedFile{engine: engine, root: root, spelled: spelled, onDisk: file.Canonical(spelled), base: read.Version}
}

func (s savedFile) hold(
	t *testing.T,
) (
	release func(),
) {
	t.Helper()
	release, err := s.engine.Claims().File(t.Context(), s.onDisk)
	require.NoError(t, err)
	return release
}

func (s savedFile) isQueued() bool {
	now, cancel := context.WithCancel(context.Background())
	cancel()
	release, err := s.engine.Claims().File(now, s.spelled)
	if err != nil {
		return true
	}
	release()
	return false
}

func (s savedFile) save(
	ctx context.Context,
) (
	done <-chan error,
) {
	return async(func() error {
		_, err := s.engine.WriteContent(ctx, s.root, "dir/f", file.Replacement{Content: "saved", BaseVersion: s.base})
		return err
	})
}

func async(
	run func() error,
) (
	done <-chan error,
) {
	results := make(chan error, 1)
	go func() { results <- run() }()
	done = results
	return done
}

func await(
	t *testing.T,
	done <-chan error,
) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(lockDeadline):
		require.FailNow(t, "deadlocked")
		return nil
	}
}

func (tc treeChange) waitsForTheSave(
	t *testing.T,
) {
	s := newSavedFile(t)
	release := s.hold(t)
	changed := async(func() error { return tc.apply(s.engine, s.root) })
	require.Eventually(t, s.isQueued, lockDeadline, time.Millisecond)
	assert.FileExists(t, s.spelled)
	assert.Empty(t, changed)

	release()

	require.NoError(t, await(t, changed))
	assert.NoFileExists(t, s.spelled)
}

func (tc treeChange) holdsBackTheSave(
	t *testing.T,
) {
	s := newSavedFile(t)
	release := s.hold(t)
	changed := async(func() error { return tc.apply(s.engine, s.root) })
	require.Eventually(t, s.isQueued, lockDeadline, time.Millisecond)
	saved := s.save(t.Context())

	release()

	require.NoError(t, await(t, changed))
	require.ErrorIs(t, await(t, saved), file.ErrDocumentChanged)
	assert.NoFileExists(t, s.spelled)
}

func TestEngine_ATreeChangeWaitsForTheSaveInProgress(t *testing.T) {
	for _, tc := range treeChanges() {
		t.Run(tc.name, tc.waitsForTheSave)
	}
}

func TestEngine_ASaveBehindATreeChangeNeverBringsTheFileBack(t *testing.T) {
	for _, tc := range treeChanges() {
		t.Run(tc.name, tc.holdsBackTheSave)
	}
}

func TestEngine_ACancelledSaveStopsWaitingAndWritesNothing(t *testing.T) {
	s := newSavedFile(t)
	release := s.hold(t)
	defer release()
	ctx, cancel := context.WithCancel(t.Context())
	saved := s.save(ctx)
	require.Eventually(t, s.isQueued, lockDeadline, time.Millisecond)

	cancel()

	require.ErrorIs(t, await(t, saved), context.Canceled)
	data, err := os.ReadFile(s.spelled)
	require.NoError(t, err)
	assert.Equal(t, "read", string(data))
}

func TestEngine_AFolderChangeHoldsOnlyItsOwnSaves(t *testing.T) {
	s := newSavedFile(t)
	writeFile(t, s.root, "free", "")
	release, err := s.engine.Claims().Tree(t.Context(), filepath.Join(s.root, "dir"))
	require.NoError(t, err)
	defer release()
	other := t.TempDir()

	for _, root := range []string{s.root, other} {
		require.NoError(t, await(t, async(func() error {
			_, err := s.engine.WriteContent(t.Context(), root, "free", file.Replacement{Content: "x"})
			return err
		})))
	}
}

func TestEngine_OppositeRenamesBothReturn(t *testing.T) {
	s := newSavedFile(t)
	release := s.hold(t)
	there := async(func() error { return s.engine.Rename(s.root, "dir/f", "dir/g") })
	require.Eventually(t, s.isQueued, lockDeadline, time.Millisecond)
	back := async(func() error { return s.engine.Rename(s.root, "dir/g", "dir/f") })

	release()

	require.NoError(t, await(t, there))
	require.NoError(t, await(t, back))
	data, err := os.ReadFile(s.spelled)
	require.NoError(t, err)
	assert.Equal(t, "read", string(data))
}
