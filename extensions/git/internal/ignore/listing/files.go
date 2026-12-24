package listing

type Files interface {
	ReadFile(path string) (
		content []byte,
		err error,
	)
}
