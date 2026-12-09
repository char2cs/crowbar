package repoimport

type Files interface {
	Stat(path string) (
		found bool,
		err error,
	)
	Read(path string) (
		content []byte,
		err error,
	)
}
