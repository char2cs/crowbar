package checkout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

type Worktrees struct {
	Checkouts Checkouts
}

func (w Worktrees) Create(
	repo string,
	path string,
	branch string,
	parent lineage.Parent,
) error {
	_, err := w.Checkouts.Create(repo, path, branch, parentOf(parent))
	return err
}

func (w Worktrees) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) error {
	_, err := w.Checkouts.AddBranch(repo, path, branch, start)
	return err
}

func (w Worktrees) AddExisting(
	repo string,
	path string,
	branch string,
) error {
	_, err := w.Checkouts.AddExisting(repo, path, branch)
	return err
}

func parentOf(parent lineage.Parent) worktree.Parent {
	return worktree.Parent{Branch: parent.Branch, Worktree: parent.Worktree}
}
