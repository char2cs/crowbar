package port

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
	CaseTwin(
		repo string,
		branch string,
	) (
		twin string,
		err error,
	)
}
