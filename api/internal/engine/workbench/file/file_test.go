package file_test

import (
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
	engine *file.Engine
	root   string
	base   string
}

func newSavedFile(
	t *testing.T,
) savedFile {
	t.Helper()
	engine, _ := newEngine(t)
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "dir"), 0o700))
	writeFile(t, root, "dir/f", "read")
	read, err := engine.ReadContent(root, "dir/f")
	require.NoError(t, err)
	return savedFile{engine: engine, root: root, base: read.Version}
}

func (s savedFile) save() <-chan error {
	return async(func() error {
		_, err := s.engine.WriteContent(s.root, "dir/f", file.Replacement{Content: "saved", BaseVersion: s.base})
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
	release := s.engine.HoldPath(file.Canonical(filepath.Join(s.root, "dir", "f")))
	saved := s.save()
	require.Eventually(t, s.engine.Saving, lockDeadline, time.Millisecond)
	changed := async(func() error { return tc.apply(s.engine, s.root) })
	require.Eventually(t, s.engine.Moving, lockDeadline, time.Millisecond)
	assert.FileExists(t, filepath.Join(s.root, "dir", "f"))

	release()

	require.NoError(t, await(t, saved))
	require.NoError(t, await(t, changed))
	assert.NoFileExists(t, filepath.Join(s.root, "dir", "f"))
	if tc.moved == "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(s.root, tc.moved))
	require.NoError(t, err)
	assert.Equal(t, "saved", string(data))
}

func TestEngine_ATreeChangeWaitsForTheSaveInProgress(t *testing.T) {
	for _, tc := range treeChanges() {
		t.Run(tc.name, tc.waitsForTheSave)
	}
}

func (tc treeChange) holdsBackTheSave(
	t *testing.T,
) {
	s := newSavedFile(t)
	release := s.engine.HoldTree()
	changed := async(func() error { return tc.apply(s.engine, s.root) })
	require.Eventually(t, s.engine.Moving, lockDeadline, time.Millisecond)
	saved := s.save()

	release()

	require.NoError(t, await(t, changed))
	require.ErrorIs(t, await(t, saved), file.ErrDocumentChanged)
	assert.NoFileExists(t, filepath.Join(s.root, "dir", "f"))
}

func TestEngine_ASaveBehindATreeChangeNeverBringsTheFileBack(t *testing.T) {
	for _, tc := range treeChanges() {
		t.Run(tc.name, tc.holdsBackTheSave)
	}
}

func TestEngine_OppositeRenamesBothReturn(t *testing.T) {
	engine, _ := newEngine(t)
	root := t.TempDir()
	writeFile(t, root, "a", "kept")
	release := engine.HoldTree()
	there := async(func() error { return engine.Rename(root, "a", "b") })
	back := async(func() error { return engine.Rename(root, "b", "a") })
	require.Eventually(t, engine.Moving, lockDeadline, time.Millisecond)

	release()

	require.NoError(t, await(t, there))
	backErr := await(t, back)
	left := "a"
	if backErr != nil {
		left = "b"
	}
	data, err := os.ReadFile(filepath.Join(root, left))
	require.NoError(t, err)
	assert.Equal(t, "kept", string(data))
}
