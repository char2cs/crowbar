package workdir_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/workdir"
)

func TestRunnerTmpDirsCreate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "runners", "t1", "r1", "claude")
	require.NoError(t, workdir.NewRunnerTmpDirs().Create(dir))
	info, err := os.Stat(dir)
	require.NoError(t, err)
	require.True(t, info.IsDir())
	require.Equal(t, os.FileMode(0o700), info.Mode().Perm())
}

type reapCase struct {
	name       string
	sibling    bool
	outside    bool
	wantParent bool
	wantGrand  bool
	wantDir    bool
}

func (c reapCase) run(
	t *testing.T,
) {
	t.Helper()
	home := t.TempDir()
	base := home
	if c.outside {
		base = t.TempDir()
	}
	grand := filepath.Join(base, "t1")
	parent := filepath.Join(grand, "r1")
	dir := filepath.Join(parent, "claude")
	dirs := workdir.NewRunnerTmpDirs()
	require.NoError(t, dirs.Create(dir))
	if c.sibling {
		require.NoError(t, dirs.Create(filepath.Join(parent, "codex")))
	}
	dirs.Reap(context.Background(), home, dir)
	require.Equal(t, c.wantDir, exists(dir))
	require.Equal(t, c.wantParent, exists(parent))
	require.Equal(t, c.wantGrand, exists(grand))
}

func TestRunnerTmpDirsReap(t *testing.T) {
	tests := []reapCase{
		{name: "the directory and its empty parents are removed"},
		{name: "a parent with another runner stays", sibling: true, wantParent: true, wantGrand: true},
		{name: "a directory outside the home is left alone", outside: true, wantParent: true, wantGrand: true, wantDir: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}

func exists(
	path string,
) bool {
	_, err := os.Stat(path)
	return err == nil
}
