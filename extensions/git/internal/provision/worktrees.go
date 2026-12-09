package provision

type Worktrees interface {
	Create(
		repo string,
		path string,
		branch string,
		parent Parent,
	) error
	AddBranch(
		repo string,
		path string,
		branch string,
		start string,
	) error
	AddExisting(
		repo string,
		path string,
		branch string,
	) error
}
