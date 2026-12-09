package discard

type Worktrees interface {
	Remove(
		repo string,
		path string,
	)
	ForceRemove(
		repo string,
		path string,
	)
	ReattachMain(
		repo string,
		branch string,
	)
}
