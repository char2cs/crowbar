package provider_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"

	"github.com/stretchr/testify/require"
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

	path, err := provider.PrunePath(parent, []string{"claude"})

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
	path, err := provider.PrunePath(root, []string{"claude"})
	require.NoError(t, err)
	require.Equal(t, filepath.Join(root, "bin"), path)
}

func TestPrunePathFailsWhenTheParentCannotHoldTheMirror(t *testing.T) {
	root := t.TempDir()
	touch(t, filepath.Join(root, "bin"), "claude")
	t.Setenv("CROWBAR_FLOWS_FAKES", "")
	t.Setenv("PATH", filepath.Join(root, "bin"))
	touch(t, filepath.Join(root, "blocked"), "parent")
	_, err := provider.PrunePath(filepath.Join(root, "blocked", "parent"), []string{"claude"})
	require.Error(t, err)
}

func TestIsolatePathLeavesOnlyTheFakeProviders(t *testing.T) {
	root := t.TempDir()
	fakes, system, untouched := filepath.Join(root, "fakes"), filepath.Join(root, "system"), filepath.Join(root, "untouched")
	touch(t, fakes, "claude", "codex", "hermes")
	touch(t, system, "claude", "git", "hermes")
	touch(t, untouched, "ls")
	t.Setenv("CROWBAR_FLOWS_FAKES", fakes)
	t.Setenv("PATH", system+string(filepath.ListSeparator)+untouched)
	parent := filepath.Join(root, "work")
	require.NoError(t, os.MkdirAll(parent, 0o700))

	path, err := provider.IsolatePath(parent, nil)

	require.NoError(t, err)
	dirs := filepath.SplitList(path)
	require.Len(t, dirs, 3)
	require.Equal(t, fakes, dirs[0])
	require.Equal(t, []string{"git"}, listing(t, dirs[1]))
	require.Equal(t, untouched, dirs[2])
	t.Setenv("PATH", path)
	for _, name := range provider.ProviderCLIs() {
		resolved, lookErr := exec.LookPath(name)
		require.NoError(t, lookErr)
		require.Equal(t, filepath.Join(fakes, name), resolved)
	}
}

func TestIsolatePathAlsoHidesTheMissingCLIFromTheFakes(t *testing.T) {
	root := t.TempDir()
	fakes, system := filepath.Join(root, "fakes"), filepath.Join(root, "system")
	touch(t, fakes, "claude", "codex")
	touch(t, system, "claude", "git")
	t.Setenv("CROWBAR_FLOWS_FAKES", fakes)
	t.Setenv("PATH", system)
	parent := filepath.Join(root, "work")
	require.NoError(t, os.MkdirAll(parent, 0o700))

	path, err := provider.IsolatePath(parent, []string{"claude"})

	require.NoError(t, err)
	dirs := filepath.SplitList(path)
	require.Len(t, dirs, 2)
	require.Equal(t, []string{"codex"}, listing(t, dirs[0]))
	require.Equal(t, []string{"git"}, listing(t, dirs[1]))
}

func TestIsolatePathWithoutFakesKeepsNoProvider(t *testing.T) {
	root := t.TempDir()
	touch(t, filepath.Join(root, "system"), "claude", "git")
	t.Setenv("CROWBAR_FLOWS_FAKES", "")
	t.Setenv("PATH", filepath.Join(root, "system"))
	parent := filepath.Join(root, "work")
	require.NoError(t, os.MkdirAll(parent, 0o700))

	path, err := provider.IsolatePath(parent, nil)

	require.NoError(t, err)
	require.Equal(t, []string{"git"}, listing(t, path))
}

func TestIsolatePathFailsWhenTheParentCannotHoldTheMirror(t *testing.T) {
	root := t.TempDir()
	touch(t, filepath.Join(root, "bin"), "claude")
	t.Setenv("CROWBAR_FLOWS_FAKES", "")
	t.Setenv("PATH", filepath.Join(root, "bin"))
	touch(t, filepath.Join(root, "blocked"), "parent")
	_, err := provider.IsolatePath(filepath.Join(root, "blocked", "parent"), nil)
	require.Error(t, err)
}
