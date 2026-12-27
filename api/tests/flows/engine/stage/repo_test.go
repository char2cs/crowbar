package stage_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage/bigtree"

	"github.com/stretchr/testify/require"
)

func gitOutput(
	t *testing.T,
	dir string,
	args ...string,
) string {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), "git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	require.NoError(t, err)
	return strings.TrimSpace(string(out))
}

func TestBuildRepo(t *testing.T) {
	tests := []struct {
		name       string
		spec       stage.RepoSpec
		wantOrigin bool
	}{
		{name: "two commits and origin", spec: stage.RepoSpec{Commits: 2, Origin: true}, wantOrigin: true},
		{name: "one commit local", spec: stage.RepoSpec{Commits: 1}},
		{name: "empty", spec: stage.RepoSpec{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo, err := stage.BuildRepo(context.Background(), t.TempDir(), tc.spec)
			require.NoError(t, err)
			require.Equal(t, tc.wantOrigin, repo.Origin != "")
			require.DirExists(t, repo.Path)
		})
	}
}

func TestBuildRepoRejectsBadSpec(t *testing.T) {
	tests := []struct {
		name    string
		spec    stage.RepoSpec
		wantErr error
	}{
		{name: "negative", spec: stage.RepoSpec{Commits: -1}, wantErr: stage.ErrNegativeCommits},
		{name: "origin without commits", spec: stage.RepoSpec{Origin: true}, wantErr: stage.ErrOriginNoCommits},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := stage.BuildRepo(context.Background(), t.TempDir(), tc.spec)
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestBuildRepoWithATreeLeavesMainForGitToCheckOut(t *testing.T) {
	repo, err := stage.BuildRepo(context.Background(), t.TempDir(), stage.RepoSpec{Commits: 1, Tree: bigtree.Shape{Folders: 100, Files: 200}})
	require.NoError(t, err)

	require.Equal(t, "work", gitOutput(t, repo.Path, "rev-parse", "--abbrev-ref", "HEAD"))
	require.Equal(t, "?? scratch/", gitOutput(t, repo.Path, "status", "--porcelain"))
	require.FileExists(t, filepath.Join(repo.Path, bigtree.HiddenName))
}

func TestBuildRepoChangesTrackedFilesInLinkedWorktreesOnly(t *testing.T) {
	cases := []struct {
		name  string
		lines int
		want  string
	}{
		{name: "one line each", want: "7 files changed, 7 insertions(+)"},
		{name: "many lines each", lines: 50, want: "7 files changed, 350 insertions(+)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec := stage.RepoSpec{Commits: 1, Tree: bigtree.Shape{Folders: 100, Files: 200}, Changed: 7, Lines: tc.lines}

			repo, err := stage.BuildRepo(context.Background(), t.TempDir(), spec)

			require.NoError(t, err)
			require.Empty(t, gitOutput(t, repo.Path, "diff", "--name-only"))
			linked := filepath.Join(t.TempDir(), "linked")
			gitOutput(t, repo.Path, "worktree", "add", "-q", linked, "main")
			require.Equal(t, tc.want, gitOutput(t, linked, "diff", "--shortstat"))
		})
	}
}
