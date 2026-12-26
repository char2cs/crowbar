package subscription

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type failure string

const (
	ErrUnknown = failure("stream: unknown scope")
	ErrNoKey   = failure("stream: scope names no key")
)

func (f failure) Error() (message string) {
	return string(f)
}

func (f failure) Unwrap() (err error) {
	return problem.New(problem.InvalidArgument, string(f))
}
