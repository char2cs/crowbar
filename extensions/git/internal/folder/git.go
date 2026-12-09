package folder

type Git interface {
	Verify(dir string) error
	Worktrees(repo string) (
		worktrees []Worktree,
		err error,
	)
}
