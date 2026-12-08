package bundle

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var ErrUnpackRejected = problem.New(problem.InvalidArgument, "bad package")

type UnpackRejected struct {
	Key    string
	Reason string
}

func (e UnpackRejected) Error() string {
	return ErrUnpackRejected.Error() + ": " + e.Key + ": " + e.Reason
}

func (e UnpackRejected) Unwrap() error { return ErrUnpackRejected }

func reject(
	key string,
	reason string,
) error {
	return UnpackRejected{Key: key, Reason: reason}
}

func rejectf(
	key string,
	format string,
	args ...any,
) error {
	return UnpackRejected{Key: key, Reason: fmt.Sprintf(format, args...)}
}
