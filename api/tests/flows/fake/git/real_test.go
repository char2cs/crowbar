package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func installFake(
	t *testing.T,
	dir string,
	script string,
) string {
	t.Helper()
	path := filepath.Join(dir, gitName)
	require.NoError(t, os.WriteFile(path, []byte(script), 0o700))
	return path
}

func TestRealGitRunsTheNextGitOnPathNotItself(t *testing.T) {
	shims, genuine := t.TempDir(), t.TempDir()
	self := installFake(t, shims, "#!/bin/sh\nexit 9\n")
	installFake(t, genuine, "#!/bin/sh\nexit 4\n")

	code := realGit(context.Background(), self, shims+string(os.PathListSeparator)+genuine)([]string{"status"})

	require.Equal(t, 4, code)
}

func TestRealGitReportsASuccessfulRun(t *testing.T) {
	genuine := t.TempDir()
	installFake(t, genuine, "#!/bin/sh\nexit 0\n")

	code := realGit(context.Background(), filepath.Join(t.TempDir(), gitName), genuine)([]string{"status"})

	require.Equal(t, exitClean, code)
}

func TestRealGitWithoutAnotherGitFails(t *testing.T) {
	shims := t.TempDir()
	self := installFake(t, shims, "#!/bin/sh\nexit 9\n")

	code := realGit(context.Background(), self, shims)([]string{"status"})

	require.Equal(t, exitNoGit, code)
}
