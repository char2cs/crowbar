package port

type Paths interface {
	Exists(path string) (
		exists bool,
		err error,
	)
	Linked(path string) (
		linked bool,
		err error,
	)
}
