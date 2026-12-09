package status_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

func TestMergeBase(t *testing.T) {
	repo := fake.NewRepo(t)
	fork := repo.Git("rev-parse", "HEAD")
	repo.Git("checkout", "--quiet", "-b", "feature")
	repo.Write("b.txt", "b\n")
	repo.Git("add", "b.txt")
	repo.Git("commit", "--quiet", "-m", "b")
	reader := status.New(status.NewExecGit(repo))

	got, err := reader.MergeBase(repo.Dir(), "main", "feature")
	if err != nil || got != fork {
		t.Fatalf("merge base = %q, %v; want %q", got, err, fork)
	}
	_, err = reader.MergeBase(repo.Dir(), "missing", "feature")
	var exit *cli.GitError
	if !errors.As(err, &exit) {
		t.Fatalf("err = %v, want ExitError", err)
	}
}

func TestMergeBasePropagatesSpawnFailures(t *testing.T) {
	failure := errors.New("spawn failed")
	_, err := status.New(status.NewFailingGit(failure)).MergeBase("/repo", "a", "b")
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v", err)
	}
}
