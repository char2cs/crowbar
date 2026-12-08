package engine_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

func touch(
	t *testing.T,
	dir string,
	names ...string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(dir, 0o700))
	for _, name := range names {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o700))
	}
}

func listing(
	t *testing.T,
	dir string,
) (
	names []string,
) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestPrunePathHidesTheMissingCLIEverywhereOnThePath(t *testing.T) {
	root := t.TempDir()
	fakes, system, untouched := filepath.Join(root, "fakes"), filepath.Join(root, "system"), filepath.Join(root, "untouched")
	touch(t, fakes, "claude", "codex")
	touch(t, system, "claude", "git")
	touch(t, untouched, "ls")
	t.Setenv("CROWBAR_FLOWS_FAKES", fakes)
	t.Setenv("PATH", system+string(filepath.ListSeparator)+untouched)
	parent := filepath.Join(root, "work")
	require.NoError(t, os.MkdirAll(parent, 0o700))

	path, err := engine.PrunePath(parent, []string{"claude"})

	require.NoError(t, err)
	dirs := filepath.SplitList(path)
	require.Len(t, dirs, 3)
	require.Equal(t, []string{"codex"}, listing(t, dirs[0]))
	require.Equal(t, []string{"git"}, listing(t, dirs[1]))
	require.Equal(t, untouched, dirs[2])
	target, err := os.Readlink(filepath.Join(dirs[1], "git"))
	require.NoError(t, err)
	require.Equal(t, filepath.Join(system, "git"), target)
}

func TestPrunePathKeepsADirectoryThatHoldsNoMissingCLI(t *testing.T) {
	root := t.TempDir()
	touch(t, filepath.Join(root, "bin"), "ls")
	t.Setenv("CROWBAR_FLOWS_FAKES", "")
	t.Setenv("PATH", filepath.Join(root, "bin"))
	path, err := engine.PrunePath(root, []string{"claude"})
	require.NoError(t, err)
	require.Equal(t, filepath.Join(root, "bin"), path)
}

func TestPrunePathFailsWhenTheParentCannotHoldTheMirror(t *testing.T) {
	root := t.TempDir()
	touch(t, filepath.Join(root, "bin"), "claude")
	t.Setenv("CROWBAR_FLOWS_FAKES", "")
	t.Setenv("PATH", filepath.Join(root, "bin"))
	touch(t, filepath.Join(root, "blocked"), "parent")
	_, err := engine.PrunePath(filepath.Join(root, "blocked", "parent"), []string{"claude"})
	require.Error(t, err)
}
