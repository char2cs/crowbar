package vcs

import (
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
)

type Worktrees struct {
	Git   *Exec
	Calls []string
}

func (w *Worktrees) Create(
	repo string,
	path string,
	branch string,
	parent lineage.Parent,
) error {
	w.Calls = append(w.Calls, "create "+branch)
	return w.add(repo, "worktree", "add", "-b", branch, path, startOf(parent))
}

func (w *Worktrees) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) error {
	w.Calls = append(w.Calls, "add-branch "+branch+" "+start)
	return w.add(repo, "worktree", "add", "-b", branch, path, start)
}

func (w *Worktrees) AddExisting(
	repo string,
	path string,
	branch string,
) error {
	w.Calls = append(w.Calls, "add-existing "+branch)
	return w.add(repo, "worktree", "add", path, branch)
}

func (w *Worktrees) add(
	repo string,
	args ...string,
) error {
	result, err := w.Git.Run(repo, args...)
	if err != nil {
		return err
	}
	return cli.RequireSuccess("worktree add", result)
}
