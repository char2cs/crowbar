package space

type Worktrees interface {
	Worktrees(spaceID string) (paths []string, err error)
}
