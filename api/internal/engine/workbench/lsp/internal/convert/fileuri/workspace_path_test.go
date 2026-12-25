package fileuri_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"
)

func TestWorkspaceRelPathRelativisesOnlyPathsInsideTheWorktree(t *testing.T) {
	cases := []struct {
		name     string
		worktree string
		path     string
		want     string
	}{
		{name: "inside the worktree", worktree: "/w", path: "/w/pkg/a.go", want: "pkg/a.go"},
		{name: "outside the worktree stays absolute", worktree: "/w", path: "/other/a.go", want: "/other/a.go"},
		{name: "no worktree keeps the path", worktree: "", path: "/w/a.go", want: "/w/a.go"},
		{name: "relative input stays relative", worktree: "/w", path: "pkg/a.go", want: "pkg/a.go"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, fileuri.WorkspaceRelPath(tc.worktree, tc.path))
		})
	}
}

func throughALink(
	t *testing.T,
) (
	given string,
	stored string,
) {
	t.Helper()
	base := t.TempDir()
	given = filepath.Join(base, "link")
	require.NoError(t, os.Mkdir(filepath.Join(base, "real"), 0o700))
	require.NoError(t, os.Symlink(filepath.Join(base, "real"), given))
	stored, err := filepath.EvalSymlinks(given)
	require.NoError(t, err)
	return given, stored
}

func TestWorkspaceRelPathUnderAFolderStoredResolvedRelativisesARealPath(t *testing.T) {
	given, stored := throughALink(t)
	named, err := filepath.EvalSymlinks(given)
	require.NoError(t, err)

	assert.Equal(t, "a.go", fileuri.WorkspaceRelPath(stored, filepath.Join(named, "a.go")))
}
