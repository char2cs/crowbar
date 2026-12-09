package folder

type Paths interface {
	Exists(path string) (
		exists bool,
		err error,
	)
}
