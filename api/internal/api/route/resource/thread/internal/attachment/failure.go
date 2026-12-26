package attachment

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type failure string

const (
	ErrIDRequired        = failure("id required")
	ErrFileFieldRequired = failure("file field required")
	ErrPathAndIDRequired = failure("path and id required")
	ErrUnreadable        = failure("could not read attachment file")
	ErrIsDirectory       = failure("path is a directory, not a file")
	ErrTooLarge          = failure("attachment exceeds the size limit")
)

func (f failure) Error() (message string) {
	return string(f)
}

func (f failure) Unwrap() (err error) {
	return problem.New(f.code(), string(f))
}

func (f failure) code() (code problem.Code) {
	switch f {
	case ErrIDRequired, ErrFileFieldRequired, ErrPathAndIDRequired, ErrUnreadable, ErrIsDirectory:
		return problem.InvalidArgument
	case ErrTooLarge:
		return problem.TooLarge
	}
	return problem.Internal
}
