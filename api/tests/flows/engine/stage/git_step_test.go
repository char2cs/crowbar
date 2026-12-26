package stage_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"

	"github.com/stretchr/testify/require"
)

func TestBuildRepoHistory(t *testing.T) {
	repo, err := stage.BuildRepo(context.Background(), t.TempDir(), stage.RepoSpec{Commits: 2, Origin: true})
	require.NoError(t, err)

	require.Equal(t, "2", gitOutput(t, repo.Path, "rev-list", "--count", "HEAD"))
	require.Equal(t, "commit 2", gitOutput(t, repo.Path, "log", "-1", "--format=%s"))
	require.Equal(t, "main", gitOutput(t, repo.Path, "rev-parse", "--abbrev-ref", "HEAD"))
	require.Empty(t, gitOutput(t, repo.Path, "status", "--porcelain"))
}

func TestBuildRepoOrigin(t *testing.T) {
	repo, err := stage.BuildRepo(context.Background(), t.TempDir(), stage.RepoSpec{Commits: 2, Origin: true})
	require.NoError(t, err)

	require.Equal(t, "2", gitOutput(t, repo.Origin, "rev-list", "--count", "main"))
	require.Equal(t, "true", gitOutput(t, repo.Origin, "rev-parse", "--is-bare-repository"))
	require.Equal(t, "origin/main", gitOutput(t, repo.Path, "rev-parse", "--abbrev-ref", "@{upstream}"))
	require.Equal(t, gitOutput(t, repo.Path, "rev-parse", "HEAD"), gitOutput(t, repo.Origin, "rev-parse", "main"))
}

func TestBuildRepoLeavesNoGitWorkRunningBehindIt(t *testing.T) {
	trace := filepath.Join(t.TempDir(), "trace")
	t.Setenv("GIT_TRACE", trace)
	_, err := stage.BuildRepo(context.Background(), t.TempDir(), stage.RepoSpec{Commits: 1, Origin: true})
	require.NoError(t, err)

	traced, err := os.ReadFile(trace)
	require.NoError(t, err)
	require.Contains(t, string(traced), "commit")
	require.NotRegexp(t, `(maintenance run|gc) --auto`, string(traced))
}
