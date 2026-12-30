package port

type Rows interface {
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
