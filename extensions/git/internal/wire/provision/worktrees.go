package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type worktrees struct {
	checkouts Checkouts
}

func (w worktrees) Create(
	repo string,
	path string,
	branch string,
	parent lineage.Parent,
) error {
	_, err := w.checkouts.Create(repo, path, branch, parentOf(parent))
	return err
}

func (w worktrees) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) error {
	_, err := w.checkouts.AddBranch(repo, path, branch, start)
	return err
}

func (w worktrees) AddExisting(
	repo string,
	path string,
	branch string,
) error {
	_, err := w.checkouts.AddExisting(repo, path, branch)
	return err
}

func parentOf(parent lineage.Parent) worktree.Parent {
	return worktree.Parent{Branch: parent.Branch, Worktree: parent.Worktree}
}
