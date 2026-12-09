package cli

type Files interface {
	Stat(path string) (entry Entry, err error)
	Remove(path string) error
}
