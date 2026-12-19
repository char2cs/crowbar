package listing

type Files interface {
	ReadFile(path string) (
		content []byte,
		err error,
	)
	ReadDir(path string) (
		entries []Entry,
		err error,
	)
}
