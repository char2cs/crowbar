package tree

type Worktrees interface {
	ForceRemove(
		repo string,
		path string,
	) error
	ReattachMain(
		repo string,
		branch string,
	)
}
