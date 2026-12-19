package presence

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type failure string

const (
	ErrMemberClosed = failure("stream: presence member closed")
)

func (f failure) Error() (message string) {
	return string(f)
}

func (f failure) Unwrap() (err error) {
	return problem.New(problem.Unavailable, string(f))
}
