package thread

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type failure string

const (
	errFeedFailed = failure("its feed failed")
	errGone       = failure("That chat no longer exists")
	errUnreadable = failure("This chat's history could not be read")
)

func (f failure) Error() (message string) {
	return string(f)
}

func (f failure) Unwrap() (err error) {
	return problem.New(f.code(), string(f))
}

func (f failure) code() (code problem.Code) {
	switch f {
	case errFeedFailed:
		return problem.Internal
	case errGone:
		return problem.NotFound
	case errUnreadable:
		return problem.Unavailable
	}
	return problem.Internal
}
