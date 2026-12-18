package ownership

type Paths interface {
	EvalSymlinks(
		path string,
	) (
		resolved string,
		err error,
	)

	Exists(
		path string,
	) bool
}
