package domain

import (
	"strconv"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type IdempotencyKey string

func NewIdempotencyKey(
	raw string,
) (
	IdempotencyKey,
	error,
) {
	if raw == "" {
		return "", problem.New(problem.InvalidArgument, "idempotency key is empty")
	}
	return IdempotencyKey(raw), nil
}

func AttemptKey(
	operationID string,
	attempt int,
) IdempotencyKey {
	return IdempotencyKey(operationID + "/attempt-" + strconv.Itoa(attempt))
}

func (k IdempotencyKey) String() string { return string(k) }
