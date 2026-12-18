package branch

type WorktreeView struct {
	Worktrees Worktrees
}

func (v WorktreeView) AddBranch(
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

func (v WorktreeView) Remove(
	repo string,
	path string,
) {
	v.Worktrees.Remove(repo, path)
}
