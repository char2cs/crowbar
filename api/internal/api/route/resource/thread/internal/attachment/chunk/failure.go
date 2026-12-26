package chunk

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type failure string

const (
	ErrBeginBodyInvalid    = failure("id and fileName required")
	ErrCompleteBodyInvalid = failure("fileName required")
	ErrOffsetRequired      = failure("offset required")
)

func (f failure) Error() (message string) {
	return string(f)
}

func (f failure) Unwrap() (err error) {
	return problem.New(problem.InvalidArgument, string(f))
}
