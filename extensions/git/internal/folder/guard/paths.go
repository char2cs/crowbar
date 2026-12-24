package repo

type Paths interface {
	Exists(path string) (
		exists bool,
		err error,
	)
}
