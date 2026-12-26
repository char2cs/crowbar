package sidebar

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
)

func sessionTarget() session.Target {
	return session.Target{Space: "s1", Folder: "f1"}
}

func checkout(
	t *testing.T,
	folder string,
) worktree {
	t.Helper()
	path := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(path, changedFile), []byte("one\n"), 0o600))
	return worktree{folder: folder, path: path}
}

func TestWorktreeChangeAppendsALine(t *testing.T) {
	tree := checkout(t, "a")
	require.NoError(t, tree.change())
	written, err := os.ReadFile(filepath.Clean(filepath.Join(tree.path, changedFile)))
	require.NoError(t, err)
	require.Equal(t, "one\n"+changedLine, string(written))
	require.ErrorIs(t, worktree{path: t.TempDir()}.change(), os.ErrNotExist)
}

func TestBuildMakesEveryDecoratedWorktree(t *testing.T) {
	answer := growing(0)
	open := &fakeSession{answer: func(
		request binding.Request,
	) string {
		if request.Path == "/v1/spaces/s1/decorations" {
			return subtitles("main", "made")
		}
		return answer(request)
	}}
	trees, err := build(context.Background(), open, sessionTarget(), 3)
	require.NoError(t, err)
	require.Equal(t, []worktree{{folder: "made", path: "/wt"}, {folder: "made", path: "/wt"}, {folder: "made", path: "/wt"}}, trees)
}

func TestBuildStopsAtAWorktreeThatNeverAppears(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	open := &fakeSession{answer: func(binding.Request) string {
		cancel()
		return `{}`
	}}
	_, err := build(ctx, open, sessionTarget(), 1)
	require.ErrorContains(t, err, "worktree 0")
}
