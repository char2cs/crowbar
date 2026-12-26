package branch

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/port"
)

type worktreeView struct {
	Worktrees Worktrees
}

func (v worktreeView) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) (
	sha string,
	err error,
) {
	added, err := v.Worktrees.AddBranch(repo, path, branch, start)
	if err != nil {
		return "", err
	}
	return added.StartSha, nil
}

func (v worktreeView) Remove(
	repo string,
	path string,
) {
	v.Worktrees.Remove(repo, path)
}

func (v worktreeView) CaseTwin(
	repo string,
	branch string,
) (
	twin string,
	err error,
) {
	return v.Worktrees.CaseTwin(repo, branch)
}

func New(
	worktrees Worktrees,
) port.Tree {
	return worktreeView{
		Worktrees: worktrees,
	}
}
