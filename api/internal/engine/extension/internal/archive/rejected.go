package archive

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrRejected = problem.New(problem.InvalidArgument, "bad package")

type Rejected struct {
	Key    string
	Reason string
}

func (e Rejected) Error() string {
	return ErrRejected.Error() + ": " + e.Key + ": " + e.Reason
}

func (e Rejected) Detail() string {
	return fmt.Sprintf("This is a bad package and was not installed. %s: %s.", e.Key, e.Reason)
}

func (e Rejected) Unwrap() error { return ErrRejected }

func Reject(
	key string,
	reason string,
) error {
	return Rejected{Key: key, Reason: reason}
}

func Rejectf(
	key string,
	format string,
	args ...any,
) error {
	return Rejected{Key: key, Reason: fmt.Sprintf(format, args...)}
}
