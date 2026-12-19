package rig

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
)

type ExecGit struct {
	Exec    *process.Exec
	Failure error
}

func (g *ExecGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if g.Failure != nil {
		return cli.Result{}, g.Failure
	}
	child, err := g.Exec.Run(process.Command{Template: gitTemplate, Args: args, Cwd: dir})
	if err != nil {
		return cli.Result{}, err
	}
	stdout, stderr := child.Output()
	exit, err := child.Wait()
	return cli.Result{Stdout: string(stdout), Stderr: string(stderr), ExitCode: int(exit)}, err
}

type gitWorktrees struct {
	Git   *ExecGit
	Calls []string
}

func (w *gitWorktrees) Create(
	repo string,
	path string,
	branch string,
	parent lineage.Parent,
) error {
	w.Calls = append(w.Calls, "create "+branch)
	return w.add(repo, "worktree", "add", "-b", branch, path, startOf(parent))
}

func (w *gitWorktrees) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) error {
	w.Calls = append(w.Calls, "add-branch "+branch+" "+start)
	return w.add(repo, "worktree", "add", "-b", branch, path, start)
}

func (w *gitWorktrees) AddExisting(
	repo string,
	path string,
	branch string,
) error {
	w.Calls = append(w.Calls, "add-existing "+branch)
	return w.add(repo, "worktree", "add", path, branch)
}

func (w *gitWorktrees) add(
	repo string,
	args ...string,
) error {
	result, err := w.Git.Run(repo, args...)
	if err != nil {
		return err
	}
	return cli.RequireSuccess("worktree add", result)
}

func startOf(parent lineage.Parent) string {
	if parent.Branch == "" {
		return "HEAD"
	}
	return parent.Branch
}

type headStarts struct{}

func (headStarts) ParentStart(
	_ string,
	parent lineage.Parent,
) string {
	return startOf(parent)
}

type TestKeys struct{}

func (TestKeys) Parse(key string) (
	owner lineage.Owner,
	found bool,
) {
	rest, found := strings.CutPrefix(key, RepoPrefix)
	if !found {
		return lineage.Owner{}, false
	}
	if root, path, split := strings.Cut(rest, WorktreeMark); split {
		return lineage.Owner{Kind: lineage.KindWorktree, Root: root, Path: path}, true
	}
	if root, branch, split := strings.Cut(rest, BranchMark); split {
		return lineage.Owner{Kind: lineage.KindPlaceholder, Root: root, Branch: branch}, true
	}
	return lineage.Owner{Kind: lineage.KindRepo, Root: rest}, true
}

func (TestKeys) Worktree(
	root string,
	path string,
) string {
	return RepoPrefix + root + WorktreeMark + path
}
