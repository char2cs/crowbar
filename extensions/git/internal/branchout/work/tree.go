package work

type Tree interface {
	AddBranch(
		repo string,
		path string,
		branch string,
		start string,
	) (
		sha string,
		err error,
	)
	Remove(
		repo string,
		path string,
	)
}
