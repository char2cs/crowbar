package branchout

type worktreeView struct {
	worktrees Worktrees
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
	added, err := v.worktrees.AddBranch(repo, path, branch, start)
	if err != nil {
		return "", err
	}
	return added.StartSha, nil
}

func (v worktreeView) Remove(
	repo string,
	path string,
) {
	v.worktrees.Remove(repo, path)
}
