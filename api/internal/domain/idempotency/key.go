package idempotency

import (
	"strconv"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Key string

func NewKey(
	raw string,
) (
	Key,
	error,
) {
	if raw == "" {
		return "", problem.New(problem.InvalidArgument, "idempotency key is empty")
	}
	return Key(raw), nil
}

func AttemptKey(
	operationID string,
	attempt int,
) Key {
	return Key(operationID + "/attempt-" + strconv.Itoa(attempt))
}

func (k Key) String() string { return string(k) }
