package listing

type Files interface {
	Exists(path string) (
		exists bool,
		err error,
	)
	ReadFile(path string) (
		content []byte,
		err error,
	)
}
