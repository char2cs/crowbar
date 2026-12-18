package fake_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
)

func TestNewRepoHasOneCommitOnMain(t *testing.T) {
	repo := fake.NewRepo(t)
	cases := []struct {
		name string
		args []string
		want string
	}{
		{name: "branch is main", args: []string{"branch", "--show-current"}, want: "main"},
		{name: "one commit", args: []string{"rev-list", "--count", "HEAD"}, want: "1"},
		{name: "subject", args: []string{"log", "-1", "--format=%s"}, want: "first"},
		{name: "clean tree", args: []string{"status", "--porcelain"}, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireEqual(t, repo.Git(tc.args...), tc.want)
		})
	}
}

func TestRepoWriteAndGit(t *testing.T) {
	repo := fake.NewRepo(t)
	repo.Write("dir/b.txt", "b\n")
	content, err := os.ReadFile(filepath.Join(repo.Dir(), "dir", "b.txt"))
	requireNoError(t, err)
	requireEqual(t, string(content), "b\n")
	requireEqual(t, strings.Contains(repo.Git("status", "--porcelain"), "?? dir/"), true)
	repo.Git("checkout", "-q", "-b", "feature")
	requireEqual(t, repo.Git("branch", "--show-current"), "feature")
}

func TestRepoProcessRunsInTheFixture(t *testing.T) {
	repo := fake.NewRepo(t)
	child, err := repo.Process().Run(process.Command{Template: "git", Args: []string{"rev-parse", "--show-toplevel"}, Cwd: repo.Dir()})
	requireNoError(t, err)
	stdout, _ := child.Output()
	resolved, err := filepath.EvalSymlinks(repo.Dir())
	requireNoError(t, err)
	requireEqual(t, strings.TrimSpace(string(stdout)), resolved)
}
