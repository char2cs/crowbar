package status_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/status"
)

func TestRevParse(t *testing.T) {
	repo := fake.NewRepo(t)
	head := repo.Git("rev-parse", "HEAD")
	reader := status.New(status.NewExecGit(repo))

	got, err := reader.RevParse(repo.Dir(), "HEAD")
	if err != nil || got != head {
		t.Fatalf("rev-parse = %q, %v; want %q", got, err, head)
	}
	_, err = reader.RevParse(repo.Dir(), "missing")
	var exit *status.ExitError
	if !errors.As(err, &exit) || exit.ExitCode != 1 {
		t.Fatalf("err = %v, want exit 1", err)
	}
}

func TestRevParsePropagatesSpawnFailures(t *testing.T) {
	failure := errors.New("spawn failed")
	_, err := status.New(status.NewFailingGit(failure)).RevParse("/repo", "HEAD")
	if !errors.Is(err, failure) {
		t.Fatalf("err = %v", err)
	}
}
