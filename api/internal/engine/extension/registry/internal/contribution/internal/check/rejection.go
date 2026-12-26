package check

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrRejected = problem.New(problem.InvalidArgument, "bad contribution")

type Rejection struct {
	Key    string
	Reason string
}

func (e Rejection) Error() string {
	return ErrRejected.Error() + ": " + e.Key + ": " + e.Reason
}

func (e Rejection) Unwrap() error { return ErrRejected }

func Reject(
	key string,
	reason string,
) error {
	return Rejection{Key: key, Reason: reason}
}

func Rejectf(
	key string,
	format string,
	args ...any,
) error {
	return Rejection{Key: key, Reason: fmt.Sprintf(format, args...)}
}

func Element(
	collection string,
	index int,
) string {
	return fmt.Sprintf("%s[%d]", collection, index)
}

func Member(
	owner string,
	field string,
) string {
	return owner + "." + field
}
