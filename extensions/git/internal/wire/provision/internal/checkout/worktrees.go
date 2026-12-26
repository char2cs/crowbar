package checkout

import (
	lineage "github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

type worktrees struct {
	Checkouts Source
}

func (w worktrees) Create(
	repo string,
	path string,
	branch string,
	parent lineage.Parent,
) error {
	_, err := w.Checkouts.Create(repo, path, branch, parentOf(parent))
	return err
}

func (w worktrees) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) error {
	_, err := w.Checkouts.AddBranch(repo, path, branch, start)
	return err
}

func (w worktrees) AddExisting(
	repo string,
	path string,
	branch string,
) error {
	_, err := w.Checkouts.AddExisting(repo, path, branch)
	return err
}

func parentOf(parent lineage.Parent) checkout.Parent {
	return checkout.Parent{Branch: parent.Branch, Worktree: parent.Worktree}
}

func NewWorktrees(
	checkouts Source,
) lineage.Worktrees {
	return worktrees{
		Checkouts: checkouts,
	}
}

func (w worktrees) ResolveHolder(
	repo string,
	branch string,
) (
	holder checkout.Holder,
	err error,
) {
	return w.Checkouts.ResolveHolder(repo, branch)
}
