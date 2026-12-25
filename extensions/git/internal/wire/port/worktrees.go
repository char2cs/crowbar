package port

type Worktrees interface {
	Worktrees(spaceID string) (
		paths []string,
		err error,
	)
	Stored(
		spaceID string,
		repo string,
	) (
		paths []string,
		err error,
	)
}
