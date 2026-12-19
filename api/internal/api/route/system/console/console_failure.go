package console

type failure string

const (
	ErrLevel = failure("level must be debug, info, warn or error")
	ErrSince = failure("since must be an unsigned integer")
)

func (f failure) Error() (message string) {
	return string(f)
}
