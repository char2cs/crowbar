package provision

type RowMaker interface {
	Make(
		space string,
		repo string,
		branch string,
		base string,
	) (
		path string,
		err error,
	)
}
