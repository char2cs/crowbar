package system

type failure string

const ErrNotDir = failure("path is not a directory")

func (f failure) Error() (message string) {
	return string(f)
}
