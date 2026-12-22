package filter

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type failure string

const (
	ErrTooLong       = failure("stream: scope too long")
	ErrTooManyScopes = failure("stream: too many scopes")
)

func (f failure) Error() (message string) {
	return string(f)
}

func (f failure) Unwrap() (err error) {
	return problem.New(problem.InvalidArgument, string(f))
}
