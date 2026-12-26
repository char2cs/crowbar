package branch_test

import (
	"path/filepath"
	"strings"
	"testing"

	branchport "github.com/char2cs/crowbar/extensions/git/internal/branchout/port"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/branchout/internal/branch"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
	port "github.com/char2cs/crowbar/extensions/git/internal/worktree/port"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/process"
)

type recordedLog struct{}

func (recordedLog) Warn(string) {}

func newTree(t *testing.T) (
	repo *fake.Repo,
	tree branchport.Tree,
) {
	t.Helper()
	repo = fake.NewRepo(t)
	runner := worktreeRunner{git: gitRunner{runner: repo.Process()}}
	return repo, branch.New(worktree.New(runner, recordedLog{}, func() []string { return []string{filepath.Dir(t.TempDir())} }, fake.OwnedWorktrees(), fake.DiskPaths{}))
}

func requireEqual(
	t *testing.T,
	got any,
	want any,
) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

type gitRunner struct {
	runner *process.Exec
}

func (g gitRunner) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	child, err := g.runner.Run(process.Command{Template: "git", Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type worktreeRunner struct {
	git gitRunner
}

func (r worktreeRunner) Run(req port.Request) (
	result port.Result,
	err error,
) {
	out, err := r.git.Run(req.Cwd, req.Args...)
	return port.Result{Stdout: out.Stdout, Stderr: out.Stderr, ExitCode: out.ExitCode}, err
}

func TestWorktreeViewAddBranchReturnsTheStartCommit(t *testing.T) {
	repo, tree := newTree(t)
	path := filepath.Join(t.TempDir(), "feat")
	sha, err := tree.AddBranch(repo.Dir(), path, "feat", "HEAD")
	if err != nil {
		t.Fatalf("AddBranch: %v", err)
	}
	requireEqual(t, sha, repo.Git("rev-parse", "HEAD"))
	requireEqual(t, repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), "feat")
	if _, err = tree.AddBranch(repo.Dir(), filepath.Join(path, "other"), "feat", "HEAD"); err == nil {
		t.Fatal("AddBranch of an existing branch succeeded")
	}
}

func TestWorktreeViewRemoveDropsTheCheckout(t *testing.T) {
	repo, tree := newTree(t)
	path := filepath.Join(filepath.Dir(t.TempDir()), "gone")
	repo.Git("worktree", "add", path, "-b", "gone")
	tree.Remove(repo.Dir(), path)
	requireEqual(t, strings.Contains(repo.Git("worktree", "list"), path), false)
}
